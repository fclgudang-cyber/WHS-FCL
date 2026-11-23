package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/timestamppb"

	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockmove"

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// StockMoveRepo Inventory move plan repository (modeled after the planning role of Odoo stock.move).
// No standalone CRUD API is exposed - moves exist only as nested child records of a picking,
// created via CreateMovesForPicking and read via GetMovesByPicking.
type StockMoveRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	stateConverter *mapper.EnumTypeConverter[inventoryV1.StockMove_State, stockmove.State]
}

func NewStockMoveRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *StockMoveRepo {
	repo := &StockMoveRepo{
		log:       ctx.NewLoggerHelper("stock_move/repo/core-service"),
		entClient: entClient,
	}
	repo.stateConverter = mapper.NewEnumTypeConverter[inventoryV1.StockMove_State, stockmove.State](inventoryV1.StockMove_State_name, inventoryV1.StockMove_State_value)
	return repo
}

// CreateMovesForPicking Batch-create child move plans for a picking (status always DRAFT).
// source/dest locations are passed in by the caller (StockPickingRepo.Create), derived from the picking's
// location - the client does not set per-move locations directly (modeled after Odoo's
// _create_stock_moves / _prepare_stock_move_vals for location sourcing).
func (r *StockMoveRepo) CreateMovesForPicking(
	ctx context.Context,
	pickingID uint32,
	sourceLocationID, destinationLocationID uint32,
	moves []*inventoryV1.StockMove,
) error {
	if pickingID == 0 || len(moves) == 0 {
		return nil
	}

	for _, move := range moves {
		if move == nil {
			continue
		}
		builder := r.entClient.Client().StockMove.Create().
			SetPickingID(pickingID).
			SetSourceLocationID(sourceLocationID).
			SetDestinationLocationID(destinationLocationID).
			SetState(stockmove.StateDraft).
			SetCreatedAt(time.Now())
		if move.ProductCode != nil {
			builder.SetNillableProductCode(move.ProductCode)
		}
		if move.PlannedQuantity != nil {
			builder.SetNillablePlannedQuantity(move.PlannedQuantity)
		if move.LotName != nil {
			builder.SetNillableLotName(move.LotName)
		}
		if move.ExpiryDate != nil {
			et := move.ExpiryDate.AsTime()
			builder.SetNillableExpiryDate(&et)
		}
		}
		if _, err := builder.Save(ctx); err != nil {
			r.log.Errorf("insert stock_move failed: %s", err.Error())
			return inventoryV1.ErrorInternalServerError("insert stock_move failed")
		}
	}
	return nil
}

// GetMovesByPicking Get all child moves of a picking (with status, for Get assembly and Validate
// execution). Only call outside a transaction (Validate uses GetConfirmedMovesByPickingTx).
func (r *StockMoveRepo) GetMovesByPicking(
	ctx context.Context,
	pickingID uint32,
) []*inventoryV1.StockMove {
	rows, err := r.entClient.Client().StockMove.Query().
		Where(stockmove.PickingIDEQ(pickingID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query stock_moves by picking failed: %s", err.Error())
		return nil
	}
	return r.mapMoveRows(rows)
}

// GetConfirmedMovesByPickingTx Get child moves in CONFIRMED status for a picking (for
// StockPickingService.Validate to execute within a transaction).
func (r *StockMoveRepo) GetConfirmedMovesByPickingTx(
	ctx context.Context,
	tx *ent.Tx,
	pickingID uint32,
) ([]*inventoryV1.StockMove, error) {
	rows, err := tx.StockMove.Query().
		Where(stockmove.PickingIDEQ(pickingID), stockmove.StateEQ(stockmove.StateConfirmed)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query confirmed stock_moves tx failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("query confirmed stock_moves failed")
	}
	return r.mapMoveRows(rows), nil
}

// TransitionMoveStateTx Atomic status transition within a transaction: only update when the current status is from
// to to. Zero affected rows means a concurrent change occurred; return Conflict.
func (r *StockMoveRepo) TransitionMoveStateTx(
	ctx context.Context,
	tx *ent.Tx,
	id uint32,
	from, to inventoryV1.StockMove_State,
) error {
	fromEntity := *r.stateConverter.ToEntity(trans.Ptr(from))
	toEntity := *r.stateConverter.ToEntity(trans.Ptr(to))

	builder := tx.StockMove.Update().
		Where(stockmove.IDEQ(id)).
		Where(stockmove.StateEQ(fromEntity)).
		SetState(toEntity).
		SetUpdatedAt(time.Now())

	n, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("transition stock_move state failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("transition stock_move state failed")
	}
	if n == 0 {
		return inventoryV1.ErrorConflict("stock_move state changed concurrently")
	}
	return nil
}

// CancelDraftMovesTx Set all DRAFT moves in a picking to CANCELLED (batch within a transaction,
// for use by StockPickingService.Cancel).
func (r *StockMoveRepo) CancelDraftMovesTx(
	ctx context.Context,
	tx *ent.Tx,
	pickingID uint32,
) error {
	builder := tx.StockMove.Update().
		Where(stockmove.PickingIDEQ(pickingID), stockmove.StateEQ(stockmove.StateDraft)).
		SetState(stockmove.StateCancelled).
		SetUpdatedAt(time.Now())

	if _, err := builder.Save(ctx); err != nil {
		r.log.Errorf("cancel draft stock_moves failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("cancel draft stock_moves failed")
	}
	return nil
}

// CancelConfirmedMovesTx Set all CONFIRMED moves in a picking to CANCELLED.
func (r *StockMoveRepo) CancelConfirmedMovesTx(
	ctx context.Context,
	tx *ent.Tx,
	pickingID uint32,
) error {
	builder := tx.StockMove.Update().
		Where(stockmove.PickingIDEQ(pickingID), stockmove.StateEQ(stockmove.StateConfirmed)).
		SetState(stockmove.StateCancelled).
		SetUpdatedAt(time.Now())

	if _, err := builder.Save(ctx); err != nil {
		r.log.Errorf("cancel confirmed stock_moves failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("cancel confirmed stock_moves failed")
	}
	return nil
}

// DeleteMovesByPicking Delete all child moves of a picking (for cascading cleanup when
// StockPickingRepo.Delete deletes the picking).
func (r *StockMoveRepo) DeleteMovesByPicking(ctx context.Context, pickingID uint32) error {
	_, err := r.entClient.Client().StockMove.Delete().
		Where(stockmove.PickingIDEQ(pickingID)).
		Exec(ctx)
	if err != nil {
		r.log.Errorf("delete stock_moves by picking failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("delete stock_moves failed")
	}
	return nil
}

// mapMoveRows Map ent.StockMove rows to DTOs. Note that state is converted
// by stateConverter.
func (r *StockMoveRepo) mapMoveRows(rows []*ent.StockMove) []*inventoryV1.StockMove {
	items := make([]*inventoryV1.StockMove, 0, len(rows))
	for _, row := range rows {
		dto := &inventoryV1.StockMove{
			Id:                    trans.Ptr(row.ID),
			PickingId:             row.PickingID,
			ProductCode:           row.ProductCode,
			SourceLocationId:      row.SourceLocationID,
			DestinationLocationId: row.DestinationLocationID,
			PlannedQuantity:       row.PlannedQuantity,
			State:                 r.stateConverter.ToDTO(row.State),
			Remark:                row.Remark,
			LotName:               row.LotName,
		}
		if row.ExpiryDate != nil {
			dto.ExpiryDate = timestamppb.New(*row.ExpiryDate)
		}
		items = append(items, dto)
	}
	return items
}
