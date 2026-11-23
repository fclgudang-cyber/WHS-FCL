package service

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/purchase"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/purchaseline"

	purchaseV1 "github.com/Mikdad-Force/Ghost/api/gen/go/purchase/service/v1"
	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// PurchaseService arrival notice service (M1 inbound chain: announce → receive → putaway).
//
// Responsibility boundaries:
//   - Document CRUD and state-machine transitions (announce/cancel/close)
//   - Receive: prevent over-receipt → create an INCOMING picking (source = SUPPLIER virtual location,
//     dest = warehouse receiving location) and confirm moves in the same transaction — stock is posted via picking Validate
//   - Putaway: prevent over-putaway → create an INTERNAL picking (receiving location → target location)
//     and confirm moves in the same transaction — putaway moves stock into the location via picking Validate
//
// Document quantity rules (over-receipt/over-putaway prevention) are maintained in this service; stock quantity rules are
// maintained by StockPickingService.Validate; the two are bridged only through the picking.
type PurchaseService struct {
	purchaseV1.UnimplementedPurchaseServiceServer

	log *log.Helper

	purchaseRepo          *data.PurchaseRepo
	locationRepo     *data.LocationRepo
	stockPickingRepo *data.StockPickingRepo
}

func NewPurchaseService(
	ctx *bootstrap.Context,
	purchaseRepo *data.PurchaseRepo,
	locationRepo *data.LocationRepo,
	stockPickingRepo *data.StockPickingRepo,
) *PurchaseService {
	return &PurchaseService{
		log:              ctx.NewLoggerHelper("purchase/service/core-service"),
		purchaseRepo:          purchaseRepo,
		locationRepo:     locationRepo,
		stockPickingRepo: stockPickingRepo,
	}
}

func (s *PurchaseService) List(ctx context.Context, req *paginationV1.PagingRequest) (*purchaseV1.ListPurchaseResponse, error) {
	return s.purchaseRepo.List(ctx, req)
}

func (s *PurchaseService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*purchaseV1.CountPurchaseResponse, error) {
	count, err := s.purchaseRepo.Count(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &purchaseV1.CountPurchaseResponse{Count: uint64(count)}, nil
}

func (s *PurchaseService) Get(ctx context.Context, req *purchaseV1.GetPurchaseRequest) (*purchaseV1.Purchase, error) {
	return s.purchaseRepo.Get(ctx, req)
}

func (s *PurchaseService) GetByNumber(ctx context.Context, req *purchaseV1.GetPurchaseByNumberRequest) (*purchaseV1.Purchase, error) {
	if req == nil || req.GetNumber() == "" {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}
	return s.purchaseRepo.GetByNumber(ctx, req.GetNumber())
}

func (s *PurchaseService) Create(ctx context.Context, req *purchaseV1.CreatePurchaseRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}

	if req.Data.GetWarehouseCode() == "" {
		return nil, purchaseV1.ErrorBadRequest("warehouse_code is required")
	}

	// document number/status are generated server-side; client-supplied values are ignored.
	req.Data.PurchaseNumber = nil
	req.Data.Status = nil

	if _, err := s.purchaseRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *PurchaseService) Update(ctx context.Context, req *purchaseV1.UpdatePurchaseRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil || req.GetId() == 0 {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}

	old, err := s.purchaseRepo.Get(ctx, &purchaseV1.GetPurchaseRequest{QueryBy: &purchaseV1.GetPurchaseRequest_Id{Id: req.GetId()}})
	if err != nil {
		return nil, err
	}

	// Only drafts can be modified.
	if old.GetStatus() != purchaseV1.PurchaseStatus_PURCHASE_DRAFT {
		return nil, purchaseV1.ErrorConflict("only draft purchase can be updated")
	}

	// document number/status cannot be changed.
	req.Data.PurchaseNumber = nil
	req.Data.Status = nil

	if _, err := s.purchaseRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *PurchaseService) Delete(ctx context.Context, req *purchaseV1.DeletePurchaseRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}

	old, err := s.purchaseRepo.Get(ctx, &purchaseV1.GetPurchaseRequest{QueryBy: &purchaseV1.GetPurchaseRequest_Id{Id: req.GetId()}})
	if err != nil {
		return nil, err
	}

	// Only draft/cancelled documents can be deleted.
	if old.GetStatus() != purchaseV1.PurchaseStatus_PURCHASE_DRAFT &&
		old.GetStatus() != purchaseV1.PurchaseStatus_PURCHASE_CANCELLED {
		return nil, purchaseV1.ErrorConflict("only draft or cancelled purchase can be deleted")
	}

	if err := s.purchaseRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// transition generic state transition (state-machine validation + conditional update).
func (s *PurchaseService) transition(ctx context.Context, id uint32, action string) (*emptypb.Empty, error) {
	to := purchaseActionTarget(action)

	old, err := s.purchaseRepo.Get(ctx, &purchaseV1.GetPurchaseRequest{QueryBy: &purchaseV1.GetPurchaseRequest_Id{Id: id}})
	if err != nil {
		return nil, err
	}

	from := old.GetStatus()
	if !purchaseCanTransition(from, to) {
		return nil, purchaseV1.ErrorConflict("invalid purchase status transition (%s → %s)", from, to)
	}

	tx, err := s.purchaseRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { s.purchaseRepo.FinishTx(tx, err) }()

	if err = s.purchaseRepo.TransitionStatusTx(ctx, tx, id,
		entPurchaseStatus(from), entPurchaseStatus(to)); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *PurchaseService) Announce(ctx context.Context, req *purchaseV1.AnnouncePurchaseRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}
	return s.transition(ctx, req.GetId(), "announce")
}

func (s *PurchaseService) Cancel(ctx context.Context, req *purchaseV1.CancelPurchaseRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}
	return s.transition(ctx, req.GetId(), "cancel")
}

func (s *PurchaseService) Close(ctx context.Context, req *purchaseV1.ClosePurchaseRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}
	return s.transition(ctx, req.GetId(), "close")
}

// Receive receive stock (by line increments):
//  1. Validate document status (ANNOUNCED/RECEIVING);
//  2. Pre-check for over-receipt (pure function, fail fast);
//  3. First create an INCOMING picking (DRAFT), then atomically accumulate the received quantity row by row in a single transaction
//     (row-level conditional update guards concurrency) + first-receipt status transition + confirm moves.
//
// If the transaction fails, the picking stays DRAFT (no stock impact, can be cancelled manually) — document quantity and
// moves status are atomically consistent; there is no partially-posted window.
func (s *PurchaseService) Receive(ctx context.Context, req *purchaseV1.ReceivePurchaseRequest) (resp *purchaseV1.ReceivePurchaseResponse, err error) {
	if req == nil || req.GetPurchaseId() == 0 || len(req.GetLines()) == 0 {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}
	for _, l := range req.GetLines() {
		if l.GetPurchaseLineId() == 0 || l.GetQuantity() <= 0 {
			return nil, purchaseV1.ErrorBadRequest("each receive line requires purchase_line_id and positive quantity")
		}
	}

	old, lines, err := s.purchaseRepo.GetWithLinesTx(ctx, nil, req.GetPurchaseId())
	if err != nil {
		return nil, err
	}

	if old.Status == nil || (*old.Status != purchase.StatusAnnounced && *old.Status != purchase.StatusReceiving) {
		return nil, purchaseV1.ErrorConflict("purchase is not receivable in current status")
	}

	// pre-check for over-receipt (under concurrency, guarded by ApplyReceivedQtyTx's row-level conditional update).
	reqQty := make(map[uint32]int64, len(req.GetLines()))
	for _, l := range req.GetLines() {
		reqQty[l.GetPurchaseLineId()] += l.GetQuantity()
	}
	if violated := validateReceiveQuantities(purchaseLineFactsOf(lines), reqQty); len(violated) > 0 {
		return nil, purchaseV1.ErrorConflict(
			"receive exceeds expected quantity on line id(s) %v (over-receipt blocked)", violated)
	}

	// resolve locations: source = the tenant's supplier virtual location, dest = the warehouse receiving location.
	sourceLocID, err := s.locationRepo.GetSupplierLocationID(ctx)
	if err != nil {
		return nil, err
	}
	destLocID, err := s.locationRepo.GetLocationID(ctx, deref(old.WarehouseCode))
	if err != nil {
		return nil, err
	}

	// this receipt is split into moves by (SKU, lot, expiry) — lot info travels with the move,
	// Validate at Validate time this is used to get-or-create the lot (multiple lots received in separate rounds do not overwrite each other).
	moves := aggregateMoves(lines, req.GetLines())

	picking, err := s.stockPickingRepo.Create(ctx, &inventoryV1.CreateStockPickingRequest{
		Data: &inventoryV1.StockPicking{
			PickingType:           inventoryV1.StockPicking_INCOMING.Enum(),
			SourceLocationId:      &sourceLocID,
			DestinationLocationId: &destLocID,
			PurchaseId:                 &old.ID,
			PartnerCode:           old.PartnerCode,
			Moves:                 moves,
		},
	})
	if err != nil {
		return nil, err
	}

	tx, err := s.purchaseRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { s.purchaseRepo.FinishTx(tx, err) }()

	for _, l := range req.GetLines() {
		qc := purchaseV1.PurchaseQcStatus_QC_PASS
		if l.QcStatus != nil {
			qc = l.GetQcStatus()
		}
		var expiry *time.Time
		if l.ExpiryDate != nil {
			t := l.GetExpiryDate().AsTime()
			expiry = &t
		}
		if err = s.purchaseRepo.ApplyReceivedQtyTx(ctx, tx, l.GetPurchaseLineId(), l.GetQuantity(),
			entQcStatus(qc), l.LotName, expiry); err != nil {
			return nil, err
		}
	}

	if *old.Status == purchase.StatusAnnounced {
		if err = s.purchaseRepo.TransitionStatusTx(ctx, tx, req.GetPurchaseId(),
			entPurchaseStatus(purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED),
			entPurchaseStatus(purchaseV1.PurchaseStatus_PURCHASE_RECEIVING)); err != nil {
			return nil, err
		}
	}

	// confirm the picking's moves (DRAFT → CONFIRMED, same transaction).
	if err = s.confirmPickingMovesTx(ctx, tx, picking); err != nil {
		return nil, err
	}

	resp = &purchaseV1.ReceivePurchaseResponse{PickingId: picking.GetId()}
	err = nil
	return resp, nil
}

// Putaway put stock away (by line increments):
//  1. Validate document status (RECEIVING — ANNOUNCED has no received stock);
//  2. Pre-check for over-putaway (QC gate + remaining quantity);
//  3. Target location must be INTERNAL;
//  4. Group by target location and create INTERNAL pickings (receiving location → target location),
//     atomically accumulate the putaway quantity + confirm moves in a single transaction.
func (s *PurchaseService) Putaway(ctx context.Context, req *purchaseV1.PutawayPurchaseRequest) (resp *purchaseV1.PutawayPurchaseResponse, err error) {
	if req == nil || req.GetPurchaseId() == 0 || len(req.GetLines()) == 0 {
		return nil, purchaseV1.ErrorBadRequest("invalid parameter")
	}
	for _, l := range req.GetLines() {
		if l.GetPurchaseLineId() == 0 || l.GetQuantity() <= 0 || l.GetTargetLocationId() == 0 {
			return nil, purchaseV1.ErrorBadRequest("each putaway line requires purchase_line_id, positive quantity and target_location_id")
		}
	}

	old, lines, err := s.purchaseRepo.GetWithLinesTx(ctx, nil, req.GetPurchaseId())
	if err != nil {
		return nil, err
	}

	if old.Status == nil || *old.Status != purchase.StatusReceiving {
		return nil, purchaseV1.ErrorConflict("purchase must be in RECEIVING status for putaway")
	}

	// pre-check for over-putaway (QC gate + remaining quantity; concurrency is guarded by ApplyPutawayQtyTx).
	reqQty := make(map[uint32]int64, len(req.GetLines()))
	for _, l := range req.GetLines() {
		reqQty[l.GetPurchaseLineId()] += l.GetQuantity()
	}
	if violated := validatePutawayQuantities(purchaseLineFactsOf(lines), reqQty); len(violated) > 0 {
		return nil, purchaseV1.ErrorConflict(
			"putaway blocked on line id(s) %v (QC failed or exceeds received quantity)", violated)
	}

	// target location must be INTERNAL (a real location).
	for _, l := range req.GetLines() {
		usage, uerr := s.locationRepo.GetUsageTx(ctx, nil, l.GetTargetLocationId())
		if uerr != nil {
			return nil, uerr
		}
		if usage != inventoryV1.StockLocation_INTERNAL {
			return nil, purchaseV1.ErrorConflict("target location %d is not an internal location", l.GetTargetLocationId())
		}
	}

	// source = the warehouse receiving location; lines are grouped by target location (one INTERNAL picking per group).
	sourceLocID, err := s.locationRepo.GetLocationID(ctx, deref(old.WarehouseCode))
	if err != nil {
		return nil, err
	}

	// group by target location → aggregate moves by SKU within each group.
	byTarget := aggregatePutawayMoves(lines, req.GetLines())

	tx, err := s.purchaseRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { s.purchaseRepo.FinishTx(tx, err) }()

	var firstID uint32
	for target, moves := range byTarget {
		picking, perr := s.stockPickingRepo.Create(ctx, &inventoryV1.CreateStockPickingRequest{
			Data: &inventoryV1.StockPicking{
				PickingType:           inventoryV1.StockPicking_INTERNAL.Enum(),
				SourceLocationId:      &sourceLocID,
				DestinationLocationId: &target,
				PurchaseId:                 &old.ID,
				PartnerCode:           old.PartnerCode,
				Moves:                 moves,
			},
		})
		if perr != nil {
			err = perr
			return nil, err
		}
		if err = s.confirmPickingMovesTx(ctx, tx, picking); err != nil {
			return nil, err
		}
		if firstID == 0 {
			firstID = picking.GetId()
		}
	}

	for _, l := range req.GetLines() {
		if err = s.purchaseRepo.ApplyPutawayQtyTx(ctx, tx, l.GetPurchaseLineId(), l.GetQuantity()); err != nil {
			return nil, err
		}
	}

	resp = &purchaseV1.PutawayPurchaseResponse{PickingId: firstID}
	err = nil
	return resp, nil
}

// confirmPickingMovesTx transition all DRAFT moves of a picking to CONFIRMED (in the same transaction,
// mirroring StockPickingService.Confirm's semantics but without opening a new transaction).
func (s *PurchaseService) confirmPickingMovesTx(ctx context.Context, tx *ent.Tx, picking *inventoryV1.StockPicking) error {
	for _, move := range picking.GetMoves() {
		if move == nil || move.GetState() != inventoryV1.StockMove_DRAFT {
			continue
		}
		if err := s.stockPickingRepo.TransitionMoveStateTx(ctx, tx, move.GetId(),
			inventoryV1.StockMove_DRAFT, inventoryV1.StockMove_CONFIRMED); err != nil {
			return err
		}
	}
	return nil
}

// aggregateMoves aggregate receipt moves by (SKU, lot, expiry).
// lot/expiry facts come from the receipt request lines (ReceivePurchaseLine), not from the Purchase line snapshot —
// when one line is received in multiple lots over time, the Purchase line reflects only the "latest" fact, losing historical lot associations.
// one move per combination (lot info travels with the move; Validate persists it to the lot table);
// lines without a lot go into the (sku, "", nil) group (untracked stock).
func aggregateMoves(lines []*ent.PurchaseLine, reqLines []*purchaseV1.ReceivePurchaseLine) []*inventoryV1.StockMove {
	lineByID := make(map[uint32]*ent.PurchaseLine, len(lines))
	for _, l := range lines {
		lineByID[l.ID] = l
	}

	type moveKey struct {
		sku    string
		lot    string
		expiry string
	}
	merged := make(map[moveKey]int64)
	var keyOrder []moveKey
	for _, rl := range reqLines {
		line, ok := lineByID[rl.GetPurchaseLineId()]
		if !ok {
			continue
		}
		k := moveKey{sku: deref(line.SkuCode)}
		if rl.LotName != nil {
			k.lot = rl.GetLotName()
		}
		if rl.ExpiryDate != nil {
			k.expiry = rl.GetExpiryDate().AsTime().UTC().Format(time.RFC3339)
		}
		if _, seen := merged[k]; !seen {
			keyOrder = append(keyOrder, k)
		}
		merged[k] += rl.GetQuantity()
	}

	moves := make([]*inventoryV1.StockMove, 0, len(keyOrder))
	for _, k := range keyOrder {
		qty := merged[k]
		mv := &inventoryV1.StockMove{
			ProductCode:     &k.sku,
			PlannedQuantity: &qty,
		}
		if k.lot != "" {
			mv.LotName = &k.lot
		}
		if k.expiry != "" {
			t, _ := time.Parse(time.RFC3339, k.expiry)
			mv.ExpiryDate = timestamppb.New(t)
		}
		moves = append(moves, mv)
	}
	return moves
}

// aggregatePutawayMoves aggregate putaway moves grouped by target location:
// group = target location; within a group, putaway quantities of the same SKU are merged into one move.
func aggregatePutawayMoves(lines []*ent.PurchaseLine, reqLines []*purchaseV1.PutawayPurchaseLine) map[uint32][]*inventoryV1.StockMove {
	lineByID := make(map[uint32]*ent.PurchaseLine, len(lines))
	for _, l := range lines {
		lineByID[l.ID] = l
	}

	// (target, sku) → qty
	type groupKey struct {
		target uint32
		sku    string
	}
	qtys := make(map[groupKey]int64)
	var skuOrderPerTarget = make(map[uint32][]string)

	for _, rl := range reqLines {
		line, ok := lineByID[rl.GetPurchaseLineId()]
		if !ok {
			continue
		}
		target := rl.GetTargetLocationId()
		sku := deref(line.SkuCode)
		k := groupKey{target, sku}
		if _, seen := qtys[k]; !seen {
			skuOrderPerTarget[target] = append(skuOrderPerTarget[target], sku)
		}
		qtys[k] += rl.GetQuantity()
	}

	result := make(map[uint32][]*inventoryV1.StockMove, len(skuOrderPerTarget))
	for target, skus := range skuOrderPerTarget {
		moves := make([]*inventoryV1.StockMove, 0, len(skus))
		for _, sku := range skus {
			qty := qtys[groupKey{target, sku}]
			moves = append(moves, &inventoryV1.StockMove{
				ProductCode:     &sku,
				PlannedQuantity: &qty,
			})
		}
		result[target] = moves
	}
	return result
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefUint32(v *uint32) uint32 {
	if v == nil {
		return 0
	}
	return *v
}

func derefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

// purchaseLineFactsOf ent lines → quantity fact snapshot (pure function, validates input).
func purchaseLineFactsOf(lines []*ent.PurchaseLine) []purchaseLineFacts {
	facts := make([]purchaseLineFacts, 0, len(lines))
	for _, l := range lines {
		f := purchaseLineFacts{
			ID:          l.ID,
			ExpectedQty: derefInt64(l.ExpectedQty),
			ReceivedQty: derefInt64(l.ReceivedQty),
			PutawayQty:  derefInt64(l.PutawayQty),
			QcStatus:    purchaseV1.PurchaseQcStatus_QC_PENDING,
		}
		if l.QcStatus != nil {
			switch *l.QcStatus {
			case purchaseline.QcStatusQCPass:
				f.QcStatus = purchaseV1.PurchaseQcStatus_QC_PASS
			case purchaseline.QcStatusQCFail:
				f.QcStatus = purchaseV1.PurchaseQcStatus_QC_FAIL
			}
		}
		facts = append(facts, f)
	}
	return facts
}

// entPurchaseStatus proto → ent status enum.
func entPurchaseStatus(s purchaseV1.PurchaseStatus) purchase.Status {
	switch s {
	case purchaseV1.PurchaseStatus_PURCHASE_DRAFT:
		return purchase.StatusDraft
	case purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED:
		return purchase.StatusAnnounced
	case purchaseV1.PurchaseStatus_PURCHASE_RECEIVING:
		return purchase.StatusReceiving
	case purchaseV1.PurchaseStatus_PURCHASE_COMPLETED:
		return purchase.StatusCompleted
	case purchaseV1.PurchaseStatus_PURCHASE_CANCELLED:
		return purchase.StatusCancelled
	default:
		return purchase.StatusDraft
	}
}

// entQcStatus proto → ent QC status enum.
func entQcStatus(s purchaseV1.PurchaseQcStatus) purchaseline.QcStatus {
	switch s {
	case purchaseV1.PurchaseQcStatus_QC_PASS:
		return purchaseline.QcStatusQCPass
	case purchaseV1.PurchaseQcStatus_QC_FAIL:
		return purchaseline.QcStatusQCFail
	default:
		return purchaseline.QcStatusQCPending
	}
}
