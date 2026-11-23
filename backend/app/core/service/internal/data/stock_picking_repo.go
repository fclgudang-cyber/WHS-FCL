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
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockpicking"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockmove"

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// StockPickingRepo Picking repository (modeled after Odoo stock.picking: a first-class document with a lifecycle).
// Does not store state - the derived state is aggregated from child moves on every read (see Get).
type StockPickingRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	pickingTypeConverter *mapper.EnumTypeConverter[inventoryV1.StockPicking_PickingType, stockpicking.PickingType]
	moveStateConverter   *mapper.EnumTypeConverter[inventoryV1.StockMove_State, stockmove.State]

	mapper *mapper.CopierMapper[inventoryV1.StockPicking, ent.StockPicking]

	repository *entCrud.Repository[
		ent.StockPickingQuery, ent.StockPickingSelect,
		ent.StockPickingCreate, ent.StockPickingCreateBulk,
		ent.StockPickingUpdate, ent.StockPickingUpdateOne,
		ent.StockPickingDelete,
		predicate.StockPicking,
		inventoryV1.StockPicking, ent.StockPicking,
	]

	moveRepo *StockMoveRepo
}

func NewStockPickingRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	moveRepo *StockMoveRepo,
) *StockPickingRepo {
	repo := &StockPickingRepo{
		log:       ctx.NewLoggerHelper("stock_picking/repo/core-service"),
		entClient: entClient,
		moveRepo:  moveRepo,
	}

	repo.init()

	return repo
}

func (r *StockPickingRepo) init() {
	r.mapper = mapper.NewCopierMapper[inventoryV1.StockPicking, ent.StockPicking]()
	r.pickingTypeConverter = mapper.NewEnumTypeConverter[inventoryV1.StockPicking_PickingType, stockpicking.PickingType](inventoryV1.StockPicking_PickingType_name, inventoryV1.StockPicking_PickingType_value)
	r.moveStateConverter = mapper.NewEnumTypeConverter[inventoryV1.StockMove_State, stockmove.State](inventoryV1.StockMove_State_name, inventoryV1.StockMove_State_value)

	r.repository = entCrud.NewRepository[
		ent.StockPickingQuery, ent.StockPickingSelect,
		ent.StockPickingCreate, ent.StockPickingCreateBulk,
		ent.StockPickingUpdate, ent.StockPickingUpdateOne,
		ent.StockPickingDelete,
		predicate.StockPicking,
		inventoryV1.StockPicking, ent.StockPicking,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	r.mapper.AppendConverters(r.pickingTypeConverter.NewConverterPair())
}

func (r *StockPickingRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().StockPicking.Query()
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

func (r *StockPickingRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*inventoryV1.ListStockPickingResponse, error) {
	if req == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().StockPicking.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &inventoryV1.ListStockPickingResponse{Total: 0, Items: nil}, nil
	}

	r.backfillBridgeIds(ctx, ret.Items)

	// Compute the derived state for each picking (aggregated from child moves, not stored).
	for _, p := range ret.Items {
		ds := r.computeDerivedState(ctx, p.GetId())
		p.DerivedState = &ds
	}

	return &inventoryV1.ListStockPickingResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *StockPickingRepo) IsExist(ctx context.Context, id uint32) (bool, error) {
	exist, err := r.entClient.Client().StockPicking.Query().
		Where(stockpicking.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, inventoryV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

// GetByNumber Find a picking by number (with moves; PDA scan entry point).
func (r *StockPickingRepo) GetByNumber(ctx context.Context, number string) (*inventoryV1.StockPicking, error) {
	if number == "" {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	dto, err := r.repository.Get(ctx, r.entClient.Client().StockPicking.Query(), nil,
		stockpicking.PickingNumberEQ(number))
	if err != nil {
		return nil, err
	}

	dto.Moves = r.moveRepo.GetMovesByPicking(ctx, dto.GetId())
	return dto, nil
}

// backfillBridgeIds Batch-backfill bridge fields (wave_id/purchase_id): Nillable pointer fields
// don't match CopierMapper's value-type conversions and are silently dropped; backfill them here by id.
func (r *StockPickingRepo) backfillBridgeIds(ctx context.Context, items []*inventoryV1.StockPicking) {
	if len(items) == 0 {
		return
	}
	ids := make([]uint32, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.GetId())
	}
	rows, err := r.entClient.Client().StockPicking.Query().
		Where(stockpicking.IDIn(ids...)).
		Select(stockpicking.FieldID, stockpicking.FieldWaveID, stockpicking.FieldPurchaseID).
		All(ctx)
	if err != nil {
		r.log.Errorf("backfill picking bridge ids failed: %s", err.Error())
		return
	}
	byID := make(map[uint32]*ent.StockPicking, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	for _, it := range items {
		if row := byID[it.GetId()]; row != nil {
			it.WaveId = row.WaveID
			it.PurchaseId = row.PurchaseID
		}
	}
}

// CountTenantSince Count pickings created by a tenant since a given time (for billing quotas;
// the old ERP counted PO+SO, while WMS uses pickings as the "document" unit).
func (r *StockPickingRepo) CountTenantSince(ctx context.Context, tenantID uint32, since time.Time) (int, error) {
	return r.entClient.Client().StockPicking.Query().
		Where(stockpicking.TenantIDEQ(tenantID)).
		Where(stockpicking.CreatedAtGTE(since)).
		Count(ctx)
}

// GetOutgoingPickingIDs Get the IDs of all OUTGOING pickings, for COGS
// reports to aggregate move-line costs by month.
func (r *StockPickingRepo) GetOutgoingPickingIDs(ctx context.Context) ([]uint32, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().StockPicking.Query().
		Where(stockpicking.PickingTypeEQ(stockpicking.PickingTypeOutgoing))
	if hasTenant {
		q.Where(stockpicking.TenantIDEQ(tid))
	}
	ids, err := q.IDs(ctx)
	if err != nil {
		r.log.Errorf("query outgoing picking ids failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query outgoing picking ids failed")
	}
	return ids, nil
}

func (r *StockPickingRepo) Get(ctx context.Context, req *inventoryV1.GetStockPickingRequest) (*inventoryV1.StockPicking, error) {
	if req == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().StockPicking.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *inventoryV1.GetStockPickingRequest_Id:
		whereCond = append(whereCond, stockpicking.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}
	if dto == nil {
		return dto, nil
	}

	// Assemble child moves and compute the derived state.
	dto.Moves = r.moveRepo.GetMovesByPicking(ctx, req.GetId())
	ds := r.deriveStateFromMoves(dto.Moves)
	dto.DerivedState = &ds
	return dto, nil
}

func (r *StockPickingRepo) Create(ctx context.Context, req *inventoryV1.CreateStockPickingRequest) (*inventoryV1.StockPicking, error) {
	if req == nil || req.Data == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	// source/dest locations must be derived and set by the service layer based on picking_type + warehouse.
	if req.Data.SourceLocationId == nil || req.Data.DestinationLocationId == nil {
		return nil, inventoryV1.ErrorBadRequest("source and destination locations are required")
	}

	pickingNumber := "PK" + fmt.Sprintf("%d", time.Now().UnixMilli())

	builder := r.entClient.Client().StockPicking.Create().
		SetNillableTenantID(req.Data.TenantId).
		SetPickingNumber(pickingNumber).
		SetNillablePickingType(r.pickingTypeConverter.ToEntity(req.Data.PickingType)).
		SetNillableSourceLocationID(req.Data.SourceLocationId).
		SetNillableDestinationLocationID(req.Data.DestinationLocationId).
		SetNillablePurchaseID(req.Data.PurchaseId).
		SetNillablePartnerCode(req.Data.PartnerCode).
		SetNillableRemark(req.Data.Remark).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	t, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("insert stock_picking failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("insert stock_picking failed")
	}

	// Create nested child moves (status always DRAFT, locations inherited from the picking).
	if err := r.moveRepo.CreateMovesForPicking(
		ctx, t.ID,
		*t.SourceLocationID, *t.DestinationLocationID,
		req.Data.Moves,
	); err != nil {
		return nil, err
	}

	dto := r.mapper.ToDTO(t)
	dto.Moves = r.moveRepo.GetMovesByPicking(ctx, t.ID)
	ds := r.deriveStateFromMoves(dto.Moves)
	dto.DerivedState = &ds
	// Bridge field backfill (Nillable pointer fields silently dropped by copier): wave_id/purchase_id
	dto.WaveId = t.WaveID
	dto.PurchaseId = t.PurchaseID
	return dto, nil
}

func (r *StockPickingRepo) Delete(ctx context.Context, req *inventoryV1.DeleteStockPickingRequest) error {
	if req == nil {
		return inventoryV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	delBuilder := r.entClient.Client().StockPicking.Delete()
	delBuilder.Where(stockpicking.IDEQ(req.GetId()))
	if hasTenant {
		delBuilder.Where(stockpicking.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return inventoryV1.ErrorNotFound("stock_picking not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return inventoryV1.ErrorInternalServerError("delete failed")
	}

	// Cascadingly delete child moves.
	if err := r.moveRepo.DeleteMovesByPicking(ctx, req.GetId()); err != nil {
		r.log.Errorf("delete child moves failed: %s", err.Error())
	}

	return nil
}

// GetConfirmedMovesTx Get CONFIRMED child moves of a picking (for
// StockPickingService.Validate to execute within a transaction). Delegates to moveRepo.
func (r *StockPickingRepo) GetConfirmedMovesTx(
	ctx context.Context,
	tx *ent.Tx,
	pickingID uint32,
) ([]*inventoryV1.StockMove, error) {
	return r.moveRepo.GetConfirmedMovesByPickingTx(ctx, tx, pickingID)
}

// CancelMovesTx Set all non-terminal moves in a picking to CANCELLED (for
// use by StockPickingService.Cancel). Delegates to moveRepo.
func (r *StockPickingRepo) CancelMovesTx(
	ctx context.Context,
	tx *ent.Tx,
	pickingID uint32,
) error {
	if err := r.moveRepo.CancelDraftMovesTx(ctx, tx, pickingID); err != nil {
		return err
	}
	return r.moveRepo.CancelConfirmedMovesTx(ctx, tx, pickingID)
}

// TransitionMoveStateTx Atomic status transition within a transaction (delegates to moveRepo).
func (r *StockPickingRepo) TransitionMoveStateTx(
	ctx context.Context,
	tx *ent.Tx,
	id uint32,
	from, to inventoryV1.StockMove_State,
) error {
	return r.moveRepo.TransitionMoveStateTx(ctx, tx, id, from, to)
}

// BeginTx Start a DB transaction (for Validate to execute within a transaction).
func (r *StockPickingRepo) BeginTx(ctx context.Context) (tx *ent.Tx, err error) {
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("start transaction failed")
	}
	return tx, nil
}

func (r *StockPickingRepo) FinishTx(tx *ent.Tx, err error) {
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

// computeDerivedState Read child moves from the DB and compute the derived state (used by List, computed on each read).
func (r *StockPickingRepo) computeDerivedState(ctx context.Context, pickingID uint32) inventoryV1.StockPicking_DerivedState {
	moves := r.moveRepo.GetMovesByPicking(ctx, pickingID)
	return r.deriveStateFromMoves(moves)
}

// deriveStateFromMoves Aggregate derived state from child move statuses (modeled after Odoo _compute_state,
// simplified with no waiting/assigned/partially_available):
//   - Any DRAFT move -> DRAFT
//   - All DONE -> DONE
//   - All CANCELLED -> CANCELLED
//   - Otherwise -> CONFIRMED
func (r *StockPickingRepo) deriveStateFromMoves(moves []*inventoryV1.StockMove) inventoryV1.StockPicking_DerivedState {
	if len(moves) == 0 {
		return inventoryV1.StockPicking_DRAFT
	}
	hasDraft := false
	allDone := true
	allCancelled := true
	for _, m := range moves {
		if m == nil {
			continue
		}
		switch m.GetState() {
		case inventoryV1.StockMove_DRAFT:
			hasDraft = true
			allDone = false
			allCancelled = false
		case inventoryV1.StockMove_DONE:
			allCancelled = false
		case inventoryV1.StockMove_CANCELLED:
			allDone = false
		case inventoryV1.StockMove_CONFIRMED:
			allDone = false
			allCancelled = false
		}
	}
	if hasDraft {
		return inventoryV1.StockPicking_DRAFT
	}
	if allDone {
		return inventoryV1.StockPicking_DONE
	}
	if allCancelled {
		return inventoryV1.StockPicking_CANCELLED
	}
	return inventoryV1.StockPicking_CONFIRMED
}
