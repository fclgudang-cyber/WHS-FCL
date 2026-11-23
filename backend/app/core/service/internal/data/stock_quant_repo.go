package data

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/predicate"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stocklocation"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockquant"

	"google.golang.org/protobuf/types/known/timestamppb"

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// StockQuantRepo Inventory quantity repository (modeled after Odoo stock.quant).
// quantity is the single source of truth for inventory, changed only by StockPickingService.Validate through creating
// StockMoveLine. This repository provides atomic ApplyDelta (prevent negatives) and EnsureForLocation
// (ensure the natural-key row exists), but exposes no direct write entry point to the API.
type StockQuantRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper *mapper.CopierMapper[inventoryV1.StockQuant, ent.StockQuant]

	repository *entCrud.Repository[
		ent.StockQuantQuery, ent.StockQuantSelect,
		ent.StockQuantCreate, ent.StockQuantCreateBulk,
		ent.StockQuantUpdate, ent.StockQuantUpdateOne,
		ent.StockQuantDelete,
		predicate.StockQuant,
		inventoryV1.StockQuant, ent.StockQuant,
	]
}

func NewStockQuantRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *StockQuantRepo {
	repo := &StockQuantRepo{
		log:       ctx.NewLoggerHelper("stock_quant/repo/core-service"),
		entClient: entClient,
	}

	repo.init()

	return repo
}

// BeginTx Start a DB transaction for scenarios requiring atomic execution across multiple tables (e.g., picking validation).
// Used with FinishTx in a defer to commit/roll back based on err.
func (r *StockQuantRepo) BeginTx(ctx context.Context) (tx *ent.Tx, err error) {
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("start transaction failed")
	}
	return tx, nil
}

// FinishTx Decide whether to roll back or commit based on the caller's named return value err.
func (r *StockQuantRepo) FinishTx(tx *ent.Tx, err error) {
	if tx == nil {
		return
	}
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
		}
		return
	}
	if commitErr := tx.Commit(); commitErr != nil {
		r.log.Errorf("transaction commit failed: %s", commitErr.Error())
	}
}

func (r *StockQuantRepo) init() {
	r.mapper = mapper.NewCopierMapper[inventoryV1.StockQuant, ent.StockQuant]()

	r.repository = entCrud.NewRepository[
		ent.StockQuantQuery, ent.StockQuantSelect,
		ent.StockQuantCreate, ent.StockQuantCreateBulk,
		ent.StockQuantUpdate, ent.StockQuantUpdateOne,
		ent.StockQuantDelete,
		predicate.StockQuant,
		inventoryV1.StockQuant, ent.StockQuant,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
}

func (r *StockQuantRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().StockQuant.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *StockQuantRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*inventoryV1.ListStockQuantResponse, error) {
	if req == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().StockQuant.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &inventoryV1.ListStockQuantResponse{Total: 0, Items: nil}, nil
	}

	return &inventoryV1.ListStockQuantResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *StockQuantRepo) IsExist(ctx context.Context, id uint32) (bool, error) {
	exist, err := r.entClient.Client().StockQuant.Query().
		Where(stockquant.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, inventoryV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *StockQuantRepo) Get(ctx context.Context, req *inventoryV1.GetStockQuantRequest) (*inventoryV1.StockQuant, error) {
	if req == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().StockQuant.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *inventoryV1.GetStockQuantRequest_Id:
		whereCond = append(whereCond, stockquant.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

// FindByLocationProduct Find a quant row by location+product (read path follows tenant policy).
func (r *StockQuantRepo) FindByLocationProduct(
	ctx context.Context,
	locationID uint32,
	productCode string,
) (*inventoryV1.StockQuant, error) {
	row, err := r.entClient.Client().StockQuant.Query().
		Where(stockquant.LocationIDEQ(locationID), stockquant.ProductCodeEQ(productCode)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, inventoryV1.ErrorNotFound("stock_quant not found")
		}
		return nil, inventoryV1.ErrorInternalServerError("query stock_quant failed")
	}
	return r.mapper.ToDTO(row), nil
}

// FindByLocationProductTx Transactional variant with the same semantics as FindByLocationProduct, accepting an explicit
// *ent.Tx so the caller can run within a single DB transaction (e.g., picking validation).
func (r *StockQuantRepo) FindByLocationProductTx(
	ctx context.Context,
	tx *ent.Tx,
	locationID uint32,
	productCode string,
) (*inventoryV1.StockQuant, error) {
	row, err := tx.StockQuant.Query().
		Where(stockquant.LocationIDEQ(locationID), stockquant.ProductCodeEQ(productCode)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, inventoryV1.ErrorNotFound("stock_quant not found")
		}
		return nil, inventoryV1.ErrorInternalServerError("query stock_quant failed")
	}
	dto := r.mapper.ToDTO(row)
	// frozen: Nillable pointer field silently dropped by copier - backfill explicitly.
	dto.Frozen = row.Frozen
	return dto, nil
}

// EnsureForLocation Ensure a quant row exists before inbound (create with 0 if absent; no-op if present).
func (r *StockQuantRepo) EnsureForLocation(
	ctx context.Context,
	locationID uint32,
	productCode string,
) error {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	exist, err := r.entClient.Client().StockQuant.Query().
		Where(stockquant.LocationIDEQ(locationID), stockquant.ProductCodeEQ(productCode)).
		Exist(ctx)
	if err != nil {
		return inventoryV1.ErrorInternalServerError("query stock_quant failed")
	}
	if exist {
		return nil
	}
	builder := r.entClient.Client().StockQuant.Create().
		SetNillableLocationID(&locationID).
		SetNillableProductCode(&productCode).
		SetQuantity(0)
	if hasTenant {
		builder.SetTenantID(tid)
	}
	_, err = builder.Save(ctx)
	if err != nil {
		return inventoryV1.ErrorInternalServerError("ensure stock_quant failed")
	}
	return nil
}

// EnsureForLocationTx Transactional variant with the same semantics as EnsureForLocation.
func (r *StockQuantRepo) EnsureForLocationTx(
	ctx context.Context,
	tx *ent.Tx,
	locationID uint32,
	productCode string,
) error {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	exist, err := tx.StockQuant.Query().
		Where(stockquant.LocationIDEQ(locationID), stockquant.ProductCodeEQ(productCode)).
		Exist(ctx)
	if err != nil {
		return inventoryV1.ErrorInternalServerError("query stock_quant failed")
	}
	if exist {
		return nil
	}
	builder := tx.StockQuant.Create().
		SetNillableLocationID(&locationID).
		SetNillableProductCode(&productCode).
		SetQuantity(0)
	if hasTenant {
		builder.SetTenantID(tid)
	}
	_, err = builder.Save(ctx)
	if err != nil {
		return inventoryV1.ErrorInternalServerError("ensure stock_quant failed")
	}
	return nil
}

// ApplyDelta Atomically write back inventory quantity: quantity = quantity + delta, with the condition
// quantity + delta >= 0 to prevent negative stock (evaluated against the current value, concurrency-safe).
// Return the updated quantity; zero affected rows -> negative stock or row not found.
func (r *StockQuantRepo) ApplyDelta(
	ctx context.Context,
	id uint32,
	delta int64,
) (int64, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	builder := r.entClient.Client().StockQuant.Update().
		Where(stockquant.IDEQ(id)).
		Where(func(s *sql.Selector) {
			s.Where(sql.ExprP(fmt.Sprintf(
				"%s + %d >= 0", s.C(stockquant.FieldQuantity), delta,
			)))
		}).
		AddQuantity(delta)
	if hasTenant {
		builder.Where(stockquant.TenantIDEQ(tid))
	}

	n, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("apply stock_quant delta failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("apply stock_quant delta failed")
	}
	if n == 0 {
		return 0, inventoryV1.ErrorConflict("insufficient stock or stock_quant changed concurrently")
	}

	after, err := r.entClient.Client().StockQuant.Query().
		Where(stockquant.IDEQ(id)).
		Only(ctx)
	if err != nil {
		return 0, inventoryV1.ErrorInternalServerError("reload stock_quant failed")
	}
	return *after.Quantity, nil
}

// ApplyDeltaTx Transactional variant with the same semantics as ApplyDelta.
func (r *StockQuantRepo) ApplyDeltaTx(
	ctx context.Context,
	tx *ent.Tx,
	id uint32,
	delta int64,
) (int64, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	builder := tx.StockQuant.Update().
		Where(stockquant.IDEQ(id)).
		Where(func(s *sql.Selector) {
			s.Where(sql.ExprP(fmt.Sprintf(
				"%s + %d >= 0", s.C(stockquant.FieldQuantity), delta,
			)))
		}).
		AddQuantity(delta)
	if hasTenant {
		builder.Where(stockquant.TenantIDEQ(tid))
	}

	n, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("apply stock_quant delta failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("apply stock_quant delta failed")
	}
	if n == 0 {
		return 0, inventoryV1.ErrorConflict("insufficient stock or stock_quant changed concurrently")
	}

	after, err := tx.StockQuant.Query().
		Where(stockquant.IDEQ(id)).
		Only(ctx)
	if err != nil {
		return 0, inventoryV1.ErrorInternalServerError("reload stock_quant failed")
	}
	return *after.Quantity, nil
}

// GetCostPriceTx Read a quant's current weighted average cost within a transaction (frozen at outbound
// into stock_move_line.unit_cost for COGS accounting).
func (r *StockQuantRepo) GetCostPriceTx(
	ctx context.Context,
	tx *ent.Tx,
	quantID uint32,
) (int64, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := tx.StockQuant.Query().
		Where(stockquant.IDEQ(quantID))
	if hasTenant {
		q.Where(stockquant.TenantIDEQ(tid))
	}
	quant, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, inventoryV1.ErrorNotFound("stock_quant not found")
		}
		return 0, inventoryV1.ErrorInternalServerError("query stock_quant failed")
	}
	if quant.CostPrice == nil {
		return 0, nil
	}
	return *quant.CostPrice, nil
}

// ApplyInboundWithCostTx Atomic write-back for the inbound leg: update quantity (+=delta)
// and cost_price (weighted average) in a single UPDATE. The negative-stock guard is the same as ApplyDeltaTx
// (quantity + delta >= 0). Weighted average formula:
//   new_cost = (old_qty * old_cost + delta_qty * unit_cost) / (old_qty + delta_qty)
// Reset to unit_cost when old_qty + delta_qty = 0 (re-inbound after clearing stock).
func (r *StockQuantRepo) ApplyInboundWithCostTx(
	ctx context.Context,
	tx *ent.Tx,
	quantID uint32,
	qtyDelta int64,
	unitCost int64,
) error {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	builder := tx.StockQuant.Update().
		Where(stockquant.IDEQ(quantID)).
		// Negative-stock guard: quantity + delta >= 0
		Where(func(s *sql.Selector) {
			s.Where(sql.ExprP(fmt.Sprintf(
				"%s + %d >= 0", s.C(stockquant.FieldQuantity), qtyDelta,
			)))
		}).
		AddQuantity(qtyDelta)
	if hasTenant {
		builder.Where(stockquant.TenantIDEQ(tid))
	}

	// Weighted average cost: derived with a CASE expression at the SQL layer. When the new total is 0, take
	// unit_cost directly (avoid division by zero); otherwise take the weighted average.
	builder.Modify(func(u *sql.UpdateBuilder) {
		u.Set(
			stockquant.FieldCostPrice,
			sql.Expr(fmt.Sprintf(
				"CASE WHEN %s + %d = 0 THEN %d "+
					"ELSE (%s * %s + %d * %d) / (%s + %d) END",
				stockquant.FieldQuantity, qtyDelta, unitCost,
				stockquant.FieldQuantity, stockquant.FieldCostPrice, qtyDelta, unitCost,
				stockquant.FieldQuantity, qtyDelta,
			)),
		)
	})

	n, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("apply inbound with cost failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("apply inbound with cost failed")
	}
	if n == 0 {
		return inventoryV1.ErrorConflict("insufficient stock or stock_quant changed concurrently")
	}
	return nil
}

// SumQuantity Total inventory quantity (sum of quantity across all records).
// A SUM without GROUP BY returns one NULL row rather than zero rows on an empty set (or all-NULL column),
// and scanning directly into []int64 is rejected by database/sql, causing a dashboard 500 on an empty DB; use COALESCE
// at the SQL layer to guarantee non-NULL (ent ScanSlice does not support []NullInt64 struct slices).
func (r *StockQuantRepo) SumQuantity(ctx context.Context) (int64, error) {
	var totals []int64
	if err := r.entClient.Client().StockQuant.Query().
		Modify(func(se *sql.Selector) {
			se.Select("COALESCE(" + sql.Sum(se.C(stockquant.FieldQuantity)) + ", 0)")
		}).
		Scan(ctx, &totals); err != nil {
		r.log.Errorf("sum quantity failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("sum quantity failed")
	}
	if len(totals) == 0 {
		return 0, nil
	}
	return totals[0], nil
}

// CountDistinctSku Number of SKUs in stock (distinct count by product_code).
// product_code is nullable; NULL groups make []string scanning fail, so filter out empty values first.
func (r *StockQuantRepo) CountDistinctSku(ctx context.Context) (int, error) {
	var distinctSkus []string
	if err := r.entClient.Client().StockQuant.Query().
		Where(stockquant.ProductCodeNotNil()).
		GroupBy(stockquant.FieldProductCode).
		Scan(ctx, &distinctSkus); err != nil {
		r.log.Errorf("count distinct sku failed: %s", err.Error())
			return 0, inventoryV1.ErrorInternalServerError("count distinct sku failed")
	}
	return len(distinctSkus), nil
}

// ListLowStock Low-stock list: quantity < threshold, ascending by quantity, at most limit rows.
func (r *StockQuantRepo) ListLowStock(ctx context.Context, threshold int64, limit int) ([]*inventoryV1.StockQuant, error) {
	rows, err := r.entClient.Client().StockQuant.Query().
		Where(stockquant.QuantityLT(threshold)).
		Order(ent.Asc(stockquant.FieldQuantity)).
		Limit(limit).
		All(ctx)
	if err != nil {
		r.log.Errorf("list low stock failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("list low stock failed")
	}

	items := make([]*inventoryV1.StockQuant, 0, len(rows))
	for _, row := range rows {
		items = append(items, r.mapper.ToDTO(row))
	}
	return items, nil
}


// SetFrozen Freeze/unfreeze a quant row (conditional update).
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func derefInt64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func (r *StockQuantRepo) SetFrozen(ctx context.Context, id uint32, frozen bool) error {
	q := r.entClient.Client().StockQuant.Update().
		Where(stockquant.IDEQ(id))
	if frozen {
		q.SetFrozen(true)
	} else {
		q.ClearFrozen()
	}
	n, err := q.SetUpdatedAt(time.Now()).Save(ctx)
	if err != nil {
		r.log.Errorf("set frozen failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("set frozen failed")
	}
	if n == 0 {
		return inventoryV1.ErrorNotFound("stock_quant not found")
	}
	return nil
}

// agingRow Inventory aging aggregation query row.
type agingRow struct {
	LocationID    uint32     `json:"location_id"`
	WarehouseCode *string    `json:"warehouse_code"`
	SkuCode       *string    `json:"sku_code"`
	Quantity      int64      `json:"quantity"`
	Frozen        bool       `json:"frozen"`
	LastInbound   *time.Time `json:"last_inbound"`
}

// ListAging Inventory aging aggregation: quant rows + most recent INCOMING move-line time.
// Pure ent implementation: three queries + in-memory aggregation (quant/location/move-line), manageable at current scale;
// switch to a materialized view if production volume grows.
func (r *StockQuantRepo) ListAging(ctx context.Context, warehouseCode string) ([]*inventoryV1.StockAgingRow, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)

	// 1) In-stock quant rows (quantity > 0)
	q := r.entClient.Client().StockQuant.Query().
		Where(stockquant.QuantityGT(0))
	if hasTenant {
		q.Where(stockquant.TenantIDEQ(tid))
	}
	quants, err := q.All(ctx)
	if err != nil {
		r.log.Errorf("query aging quants failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query aging failed")
	}
	if len(quants) == 0 {
		return []*inventoryV1.StockAgingRow{}, nil
	}

	// 2) Locations (INTERNAL) mapped to warehouse_code
	locIDs := make([]uint32, 0, len(quants))
	for _, qt := range quants {
		if qt.LocationID != nil {
			locIDs = append(locIDs, *qt.LocationID)
		}
	}
	locs, err := r.entClient.Client().StockLocation.Query().
		Where(stocklocation.IDIn(locIDs...), stocklocation.UsageEQ(stocklocation.UsageInternal)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query aging locations failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query aging failed")
	}
	whByLoc := make(map[uint32]string, len(locs))
	for _, l := range locs {
		if l.WarehouseCode != nil {
			whByLoc[l.ID] = *l.WarehouseCode
		}
	}

	// 3) Most recent inbound time: aggregate by product_code + source_location_id
	ml, err := r.entClient.Client().StockMoveLine.Query().All(ctx)
	if err != nil {
		r.log.Errorf("query aging move-lines failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query aging failed")
	}
	lastInbound := make(map[string]time.Time, len(ml))
	for _, l := range ml {
		if l.SourceLocationID == nil || l.ProductCode == nil || l.CreatedAt == nil {
			continue
		}
		key := *l.ProductCode + "|" + fmt.Sprintf("%d", *l.SourceLocationID)
		if prev, ok := lastInbound[key]; !ok || l.CreatedAt.After(prev) {
			lastInbound[key] = *l.CreatedAt
		}
	}

	// 4) Assembly (warehouseCode filtering done in memory)
	out := make([]*inventoryV1.StockAgingRow, 0, len(quants))
	for _, qt := range quants {
		if qt.LocationID == nil {
			continue
		}
		wh := whByLoc[*qt.LocationID]
		if warehouseCode != "" && wh != warehouseCode {
			continue
		}
		dto := &inventoryV1.StockAgingRow{
			SkuCode:       derefStr(qt.ProductCode),
			WarehouseCode: wh,
			Quantity:      derefInt64(qt.Quantity),
			Frozen:        qt.Frozen != nil && *qt.Frozen,
		}
		if qt.CreatedAt != nil {
			dto.LastInboundAt = timestamppb.New(*qt.CreatedAt)
		}
		if qt.ProductCode != nil {
			if t, ok := lastInbound[*qt.ProductCode+"|"+fmt.Sprintf("%d", *qt.LocationID)]; ok {
				dto.LastInboundAt = timestamppb.New(t)
			}
		}
		out = append(out, dto)
	}
	return out, nil
}

// ListByProductCodes List quant rows by SKU (any warehouse), for stock checks.
func (r *StockQuantRepo) ListByProductCodes(ctx context.Context, tenantID uint32, codes []string) ([]*inventoryV1.StockQuant, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	rows, err := r.entClient.Client().StockQuant.Query().
		Where(stockquant.TenantIDEQ(tenantID), stockquant.ProductCodeIn(codes...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query stock_quant failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query stock_quant failed")
	}
	result := make([]*inventoryV1.StockQuant, 0, len(rows))
	for _, row := range rows {
		dto := r.mapper.ToDTO(row)
		dto.Frozen = row.Frozen
		result = append(result, dto)
	}
	return result, nil
}

// ListByProductCodeWithTenant Query quant rows by tenant + product code.
func (r *StockQuantRepo) ListByProductCodeWithTenant(ctx context.Context, tenantID uint32, productCode string) ([]*ent.StockQuant, error) {
	return r.entClient.Client().StockQuant.Query().
		Where(
			stockquant.TenantID(tenantID),
			stockquant.ProductCodeEQ(productCode),
		).
		All(ctx)
}

// ReserveForLocationTx Increase reserved_quantity on the quant row for the given location within a transaction.
func (r *StockQuantRepo) ReserveForLocationTx(ctx context.Context, tx *ent.Tx, locationID uint32, productCode string, qty int64) error {
	rows, err := tx.StockQuant.Query().
		Where(
			stockquant.LocationIDEQ(locationID),
			stockquant.ProductCodeEQ(productCode),
		).
		All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		_, err := tx.StockQuant.UpdateOneID(row.ID).
			AddReservedQuantity(qty).
			Save(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}
