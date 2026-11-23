package data

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/timestamppb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stocklocation"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stocklot"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockmoveline"

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// StockLotRepo Lot registry repository (record-based lots/expiry).
//
// Lot remaining quantities are not stored in this table; they are derived by aggregating inv_stock_move_lines by location usage:
// dest=INTERNAL and source!=INTERNAL counts +qty (receipt/stock gain/sales return),
// source=INTERNAL and dest!=INTERNAL counts -qty (issue/purchase return/stock loss),
// INTERNAL->INTERNAL transfers net to 0. Aggregation is done in Go (mirroring the aging report pattern).
type StockLotRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper
}

func NewStockLotRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *StockLotRepo {
	return &StockLotRepo{
		log:       ctx.NewLoggerHelper("stock_lot/repo/core-service"),
		entClient: entClient,
	}
}

// GetOrCreateTx Get-or-create a lot by (tenant, SKU, lot number) within a transaction.
// If it already exists, ignore the provided expiry (the first registration wins); concurrent conflicts are handled by re-querying via the unique index.
func (r *StockLotRepo) GetOrCreateTx(
	ctx context.Context,
	tx *ent.Tx,
	skuCode string,
	name string,
	expiry *time.Time,
) (uint32, error) {
	tid, _ := maybeTenantFromViewer(ctx)

	found, err := tx.StockLot.Query().
		Where(
			stocklot.TenantIDEQ(tid),
			stocklot.SkuCodeEQ(skuCode),
			stocklot.NameEQ(name),
		).
		Only(ctx)
	if err == nil && found != nil {
		return found.ID, nil
	}
	if err != nil && !ent.IsNotFound(err) {
		r.log.Errorf("query stock_lot failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("query stock_lot failed")
	}

	created, err := tx.StockLot.Create().
		SetTenantID(tid).
		SetSkuCode(skuCode).
		SetName(name).
		SetNillableExpiryDate(expiry).
		SetCreatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		// Unique index conflict (concurrent receipt with the same lot number) -> re-query once.
		if retry, rerr := tx.StockLot.Query().
			Where(
				stocklot.TenantIDEQ(tid),
				stocklot.SkuCodeEQ(skuCode),
				stocklot.NameEQ(name),
			).
			Only(ctx); rerr == nil && retry != nil {
			return retry.ID, nil
		}
		r.log.Errorf("insert stock_lot failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("insert stock_lot failed")
	}
	return created.ID, nil
}

// FindIdTx Find a lot ID by natural key; returns 0 if not found (no error - outbound assignment validation is handled in the service layer).
func (r *StockLotRepo) FindIdTx(
	ctx context.Context,
	tx *ent.Tx,
	skuCode string,
	name string,
) (uint32, error) {
	tid, _ := maybeTenantFromViewer(ctx)

	row, err := tx.StockLot.Query().
		Where(
			stocklot.TenantIDEQ(tid),
			stocklot.SkuCodeEQ(skuCode),
			stocklot.NameEQ(name),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		r.log.Errorf("query stock_lot failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("query stock_lot failed")
	}
	return row.ID, nil
}

// remainderOf Compute the remaining quantity of a set of lots (Go-side aggregation, mirroring the aging pattern).
// Accepts *ent.Client (either the main client or a transaction client).
func (r *StockLotRepo) remainderOf(
	ctx context.Context,
	client *ent.Client,
	lotIDs []uint32,
) (map[uint32]int64, error) {
	remainders := make(map[uint32]int64, len(lotIDs))
	if len(lotIDs) == 0 {
		return remainders, nil
	}

	lines, err := client.StockMoveLine.Query().
		Where(stockmoveline.LotIDIn(lotIDs...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query move lines for lots failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query move lines failed")
	}

	// Collect the involved locations and fetch their usage in one query (the location table is small; use a single IN query).
	locSet := map[uint32]struct{}{}
	for _, l := range lines {
		if l.SourceLocationID != nil {
			locSet[*l.SourceLocationID] = struct{}{}
		}
		if l.DestinationLocationID != nil {
			locSet[*l.DestinationLocationID] = struct{}{}
		}
	}
	locIDs := make([]uint32, 0, len(locSet))
	for id := range locSet {
		locIDs = append(locIDs, id)
	}
	locs, err := client.StockLocation.Query().
		Where(stocklocation.IDIn(locIDs...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query locations for lot aggregation failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query locations failed")
	}
	usage := make(map[uint32]string, len(locs))
	for _, l := range locs {
		if l.Usage != nil {
			usage[l.ID] = string(*l.Usage)
		}
	}

	for _, l := range lines {
		if l.LotID == nil || *l.LotID == 0 || l.ExecutedQuantity == nil {
			continue
		}
		if l.SourceLocationID == nil || l.DestinationLocationID == nil {
			continue
		}
		srcInternal := usage[*l.SourceLocationID] == "INTERNAL"
		dstInternal := usage[*l.DestinationLocationID] == "INTERNAL"
		switch {
		case dstInternal && !srcInternal:
			remainders[*l.LotID] += *l.ExecutedQuantity
		case srcInternal && !dstInternal:
			remainders[*l.LotID] -= *l.ExecutedQuantity
		}
	}
	return remainders, nil
}

// LotRemaining Read the lot remaining quantity via the main client (for list pages/service-layer validation).
func (r *StockLotRepo) LotRemaining(ctx context.Context, lotIDs []uint32) (map[uint32]int64, error) {
	return r.remainderOf(ctx, r.entClient.Client(), lotIDs)
}

// LotRemainingTx Get a single lot's remaining quantity within a transaction (for outbound assignment quantity validation).
func (r *StockLotRepo) LotRemainingTx(ctx context.Context, tx *ent.Tx, lotID uint32) (int64, error) {
	remainders, err := r.remainderOf(ctx, tx.Client(), []uint32{lotID})
	if err != nil {
		return 0, err
	}
	return remainders[lotID], nil
}

// FefoLot FEFO candidate lot.
type FefoLot struct {
	LotID     uint32
	Name      string
	Expiry    *time.Time
	Remaining int64
}

// ListFefoTx Get deductible lots for a SKU within a transaction (remaining>0, expiry ascending NULLS LAST).
// PG ASC defaults to NULLS LAST - lots without expiry are deducted last, matching the intuition of "no expiry, not first out".
func (r *StockLotRepo) ListFefoTx(
	ctx context.Context,
	tx *ent.Tx,
	skuCode string,
) ([]FefoLot, error) {
	tid, _ := maybeTenantFromViewer(ctx)

	lots, err := tx.StockLot.Query().
		Where(
			stocklot.TenantIDEQ(tid),
			stocklot.SkuCodeEQ(skuCode),
		).
		Order(ent.Asc(stocklot.FieldExpiryDate)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query fefo lots failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query fefo lots failed")
	}
	if len(lots) == 0 {
		return nil, nil
	}

	ids := make([]uint32, 0, len(lots))
	for _, l := range lots {
		ids = append(ids, l.ID)
	}
	remainders, err := r.remainderOf(ctx, tx.Client(), ids)
	if err != nil {
		return nil, err
	}

	result := make([]FefoLot, 0, len(lots))
	for _, l := range lots {
		if rem := remainders[l.ID]; rem > 0 {
			result = append(result, FefoLot{LotID: l.ID, Name: *l.Name, Expiry: l.ExpiryDate, Remaining: rem})
		}
	}
	return result, nil
}

// lotFilter PagingRequest filter string (frontend formValues JSON).
type lotFilter struct {
	SkuCode   string `json:"skuCode"`
	LotStatus string `json:"lotStatus"`
}

// List Lot inventory list: lot registry rows + aggregated remaining quantity + expiry status.
// Status (NORMAL/EXPIRING/EXPIRED) is derived, and filtering is done in Go (the number of lots
// is limited; fetch all, then filter and paginate, avoiding the fragility of an SQL CASE builder).
func (r *StockLotRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*inventoryV1.ListStockLotResponse, error) {
	if req == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	// The frontend PaginationQuery serializes formValues into the query field (filter is always empty),
	// consistent with the common filter channel used by other lists - both are supported.
	var filter lotFilter
	raw := req.GetQuery()
	if raw == "" {
		raw = req.GetFilter()
	}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &filter); err != nil {
			return nil, inventoryV1.ErrorBadRequest("invalid filter")
		}
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().StockLot.Query()
	if hasTenant {
		q = q.Where(stocklot.TenantIDEQ(tid))
	}
	if code := strings.TrimSpace(filter.SkuCode); code != "" {
		q = q.Where(stocklot.SkuCodeContainsFold(code))
	}

	rows, err := q.Order(ent.Desc(stocklot.FieldID)).All(ctx)
	if err != nil {
		r.log.Errorf("list stock lots failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("list stock lots failed")
	}

	ids := make([]uint32, 0, len(rows))
	for _, l := range rows {
		ids = append(ids, l.ID)
	}
	remainders, err := r.LotRemaining(ctx, ids)
	if err != nil {
		return nil, err
	}

	items := make([]*inventoryV1.StockLot, 0, len(rows))
	for _, l := range rows {
		remaining := remainders[l.ID]
		status := DeriveLotStatus(l.ExpiryDate, time.Now())
		if filter.LotStatus != "" && status.String() != filter.LotStatus {
			continue
		}

		item := &inventoryV1.StockLot{
			Id:                &l.ID,
			SkuCode:           l.SkuCode,
			Name:              l.Name,
			RemainingQuantity: &remaining,
			LotStatus:         &status,
		}
		if l.ExpiryDate != nil {
			item.ExpiryDate = timestamppb.New(*l.ExpiryDate)
		}
		if l.CreatedAt != nil {
			item.CreatedAt = timestamppb.New(*l.CreatedAt)
		}
		items = append(items, item)
	}

	total := uint64(len(items))
	// Go-side pagination (after status filtering).
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= len(items) {
		items = []*inventoryV1.StockLot{}
	} else if start+pageSize < len(items) {
		items = items[start : start+pageSize]
	} else {
		items = items[start:]
	}

	return &inventoryV1.ListStockLotResponse{Total: total, Items: items}, nil
}

// DeriveLotStatus Derive status from expiry: no expiry=NORMAL; <now=EXPIRED;
// <=now+30 days=EXPIRING; otherwise NORMAL.
func DeriveLotStatus(expiry *time.Time, now time.Time) inventoryV1.LotStatus {
	if expiry == nil {
		return inventoryV1.LotStatus_LOT_NORMAL
	}
	if !expiry.After(now) {
		return inventoryV1.LotStatus_LOT_EXPIRED
	}
	if !expiry.After(now.AddDate(0, 0, 30)) {
		return inventoryV1.LotStatus_LOT_EXPIRING
	}
	return inventoryV1.LotStatus_LOT_NORMAL
}
