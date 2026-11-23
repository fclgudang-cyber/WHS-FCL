package service

import (
	"time"
	"context"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"

	"google.golang.org/protobuf/types/known/emptypb"

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// defaultLowStockThreshold default low-stock threshold (used by the dashboard GetOverview;
// applies when the request does not explicitly carry a threshold).
const defaultLowStockThreshold int64 = 10

// Freeze freeze a stock row: once frozen, outbound deduction is blocked (checked by the Validate outbound leg),
// stocktaking/transfers are unrestricted.
func (s *StockQuantService) Freeze(ctx context.Context, req *inventoryV1.FreezeQuantRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}
	if err := s.stockQuantRepo.SetFrozen(ctx, req.GetId(), true); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// Unfreeze unfreeze a stock row.
func (s *StockQuantService) Unfreeze(ctx context.Context, req *inventoryV1.UnfreezeQuantRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}
	if err := s.stockQuantRepo.SetFrozen(ctx, req.GetId(), false); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// GetStockAging stock aging report: on-hand quantities bucketed by most recent inbound time (30/60/90/180+ days).
// Rule: a quant row (location+product) is associated with the creation time of its most recent INCOMING move-line
// creation time; rows with no inbound record (seed/stocktaking) fall back to quant.updated_at.
func (s *StockQuantService) GetStockAging(ctx context.Context, req *inventoryV1.GetStockAgingRequest) (*inventoryV1.StockAgingResponse, error) {
	rows, err := s.stockQuantRepo.ListAging(ctx, req.GetWarehouseCode())
	if err != nil {
		return nil, err
	}
	now := time.Now()
	resp := &inventoryV1.StockAgingResponse{Rows: rows}
	for _, r := range rows {
		days := 180
		if r.LastInboundAt != nil {
			days = int(now.Sub(r.LastInboundAt.AsTime()).Hours() / 24)
		}
		switch {
		case days < 30:
			r.BucketDays = 0
		case days < 60:
			r.BucketDays = 30
		case days < 90:
			r.BucketDays = 60
		case days < 180:
			r.BucketDays = 90
		default:
			r.BucketDays = 180
		}
	}
	return resp, nil
}

// StockQuantService stock quant service (modeled on Odoo stock.quant, read-only — quantity is only changed
// by picking validation). Provides dashboard aggregation (GetOverview) and movement trend (GetMovementTrend).
type StockQuantService struct {
	inventoryV1.UnimplementedStockQuantServiceServer

	log *log.Helper

	stockQuantRepo    *data.StockQuantRepo
	stockMoveLineRepo *data.StockMoveLineRepo
	warehouseRepo     *data.WarehouseRepo
}

func NewStockQuantService(
	ctx *bootstrap.Context,
	stockQuantRepo *data.StockQuantRepo,
	stockMoveLineRepo *data.StockMoveLineRepo,
	warehouseRepo *data.WarehouseRepo,
) *StockQuantService {
	svc := &StockQuantService{
		log:               ctx.NewLoggerHelper("stock_quant/service/core-service"),
		stockQuantRepo:    stockQuantRepo,
		stockMoveLineRepo: stockMoveLineRepo,
		warehouseRepo:     warehouseRepo,
	}

	return svc
}

func (s *StockQuantService) List(ctx context.Context, req *paginationV1.PagingRequest) (*inventoryV1.ListStockQuantResponse, error) {
	return s.stockQuantRepo.List(ctx, req)
}

func (s *StockQuantService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*inventoryV1.CountStockQuantResponse, error) {
	count, err := s.stockQuantRepo.Count(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &inventoryV1.CountStockQuantResponse{Count: uint64(count)}, nil
}

func (s *StockQuantService) Get(ctx context.Context, req *inventoryV1.GetStockQuantRequest) (*inventoryV1.StockQuant, error) {
	return s.stockQuantRepo.Get(ctx, req)
}

// GetOverview inventory overview (dashboard aggregation: warehouse count / SKU count / total stock / execution records / low-stock list).
func (s *StockQuantService) GetOverview(ctx context.Context, req *inventoryV1.GetStockQuantOverviewRequest) (*inventoryV1.StockQuantOverview, error) {
	warehouseCount, err := s.warehouseRepo.Count(ctx, nil)
	if err != nil {
		return nil, err
	}
	skuCount, err := s.stockQuantRepo.CountDistinctSku(ctx)
	if err != nil {
		return nil, err
	}
	totalQty, err := s.stockQuantRepo.SumQuantity(ctx)
	if err != nil {
		return nil, err
	}
	movementCount, err := s.stockMoveLineRepo.CountAll(ctx)
	if err != nil {
		return nil, err
	}

	threshold := req.GetLowStockThreshold()
	if threshold <= 0 {
		threshold = defaultLowStockThreshold
	}
	limit := int(req.GetLowStockLimit())
	if limit <= 0 {
		limit = 10
	}
	lowStock, err := s.stockQuantRepo.ListLowStock(ctx, threshold, limit)
	if err != nil {
		return nil, err
	}

	return &inventoryV1.StockQuantOverview{
		WarehouseCount:  uint64(warehouseCount),
		SkuCount:        uint64(skuCount),
		TotalQuantity:   totalQty,
		MovementCount:   uint64(movementCount),
		LowStockItems:   lowStock,
	}, nil
}

// GetMovementTrend daily execution record counts for the last 30 days (dashboard line chart).
func (s *StockQuantService) GetMovementTrend(ctx context.Context, req *inventoryV1.GetMovementTrendRequest) (*inventoryV1.MovementTrendResponse, error) {
	points, err := s.stockMoveLineRepo.MovementTrend(ctx)
	if err != nil {
		return nil, err
	}
	return &inventoryV1.MovementTrendResponse{Points: points}, nil
}
