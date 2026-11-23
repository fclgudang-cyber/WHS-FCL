package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// StockLotService lot service (read-only): lot balance and expiry status are derived by the repository from move lines
// derived by aggregation (record-style lot/expiry; lots are only registered via get-or-create at receipt Validate).
type StockLotService struct {
	inventoryV1.UnimplementedStockLotServiceServer

	log          *log.Helper
	stockLotRepo *data.StockLotRepo
}

func NewStockLotService(
	ctx *bootstrap.Context,
	stockLotRepo *data.StockLotRepo,
) *StockLotService {
	return &StockLotService{
		log:          ctx.NewLoggerHelper("stock_lot/service/core-service"),
		stockLotRepo: stockLotRepo,
	}
}

// List list lot inventory (with remaining quantity and expiry status; filtered by skuCode/lotStatus).
func (s *StockLotService) List(ctx context.Context, req *paginationV1.PagingRequest) (*inventoryV1.ListStockLotResponse, error) {
	return s.stockLotRepo.List(ctx, req)
}
