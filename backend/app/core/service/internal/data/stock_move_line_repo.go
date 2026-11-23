package data

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockmoveline"

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// StockMoveLineRepo Inventory move execution record repository (modeled after the execution role
// of Odoo stock.move.line). This is the only thing that can change StockQuant.quantity - created
// within the transaction of StockPickingService.Validate. append-only: only CreatedAt.
type StockMoveLineRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper
}

func NewStockMoveLineRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *StockMoveLineRepo {
	repo := &StockMoveLineRepo{
		log:       ctx.NewLoggerHelper("stock_move_line/repo/core-service"),
		entClient: entClient,
	}
	return repo
}

// CountAll Count the total number of execution records (for the dashboard's movement_count metric).
func (r *StockMoveLineRepo) CountAll(ctx context.Context) (int64, error) {
	count, err := r.entClient.Client().StockMoveLine.Query().Count(ctx)
	if err != nil {
		r.log.Errorf("count stock_move_lines failed: %s", err.Error())
		return 0, inventoryV1.ErrorInternalServerError("count stock_move_lines failed")
	}
	return int64(count), nil
}

// CreateTx Create an execution record within a transaction (modeled after the Odoo stock.move.line._action_done
// persistence action). This is the only path that can change StockQuant.quantity - the caller
// (StockPickingService.Validate) immediately calls ApplyDeltaTx in the same transaction to change quant.
// unitCost records the unit cost frozen at execution (inbound = purchase unit price, outbound = the source location quant's
// cost_price), for COGS accounting.
// lotID record-based lot: inbound leg registers the lot, outbound leg deducts by FEFO/assignment; 0=not tracked.
func (r *StockMoveLineRepo) CreateTx(
	ctx context.Context,
	tx *ent.Tx,
	moveID uint32,
	pickingID uint32,
	productCode string,
	sourceLocationID uint32,
	destinationLocationID uint32,
	executedQuantity int64,
	unitCost int64,
	lotID uint32,
) error {
	builder := tx.StockMoveLine.Create().
		SetMoveID(moveID).
		SetPickingID(pickingID).
		SetProductCode(productCode).
		SetSourceLocationID(sourceLocationID).
		SetDestinationLocationID(destinationLocationID).
		SetExecutedQuantity(executedQuantity).
		SetUnitCost(unitCost).
		SetLotID(lotID).
		SetCreatedAt(time.Now())

	if _, err := builder.Save(ctx); err != nil {
		r.log.Errorf("insert stock_move_line failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("insert stock_move_line failed")
	}
	return nil
}

// MovementTrend Daily execution record counts for the last 30 days (dashboard line chart).
//
// Same pattern as the aging report: "group by raw columns in SQL, bucket by date on the client" -
// no date functions are used in SQL (DATE() / DATE_SUB / CURDATE etc. are all
// MySQL-specific and incompatible with PostgreSQL), ensuring cross-database portability.
//
// SQL side: WHERE created_at >= cutoff (timestamp computed in Go, passed via ent predicates),
// GROUP BY created_at, COUNT(*). Each row returns a raw timestamp + count.
// Client side: format the timestamp as "2006-01-02", map onto a full 30-day date series,
// filling 0 for dates with no records.
func (r *StockMoveLineRepo) MovementTrend(ctx context.Context) ([]*inventoryV1.MovementTrendPoint, error) {
	cutoff := time.Now().AddDate(0, 0, -30)

	var rows []struct {
		CreatedAt *time.Time `sql:"created_at"`
		Count     int64      `sql:"count"`
	}
	err := r.entClient.Client().StockMoveLine.Query().
		Where(stockmoveline.CreatedAtGTE(cutoff)).
		GroupBy(stockmoveline.FieldCreatedAt).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		r.log.Errorf("movement trend query failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("movement trend failed")
	}

	// Map the query result onto a full 30-day date series, filling 0 for dates with no records.
	countByDate := make(map[string]int64, len(rows))
	for _, row := range rows {
		if row.CreatedAt == nil {
			continue
		}
		date := row.CreatedAt.Format("2006-01-02")
		countByDate[date] = row.Count
	}

	now := time.Now()
	points := make([]*inventoryV1.MovementTrendPoint, 30)
	for i := 29; i >= 0; i-- {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		count := countByDate[date]
		points[29-i] = &inventoryV1.MovementTrendPoint{
			Date:  date,
			Count: count,
		}
	}
	return points, nil
}

// CogsByMonth Aggregate COGS of outbound move lines by month (executed_quantity x unit_cost).
// The caller (FinanceReportService) first gets the list of OUTGOING picking IDs and passes it here.
// The SQL side groups by created_at and SUM(executed_quantity * unit_cost); the Go side formats
// timestamps as YYYY-MM for monthly bucketing. No date functions are used, ensuring PostgreSQL
// compatibility.
type CogsRow struct {
	Month string
	Total int64
}

func (r *StockMoveLineRepo) CogsByMonth(ctx context.Context, pickingIDs []uint32) ([]CogsRow, error) {
	if len(pickingIDs) == 0 {
		return nil, nil
	}

	type rawRow struct {
		CreatedAt *time.Time `sql:"created_at"`
		Total     int64      `sql:"total"`
	}
	var rows []rawRow

	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().StockMoveLine.Query().
		Where(stockmoveline.PickingIDIn(pickingIDs...))
	if hasTenant {
		q.Where(stockmoveline.TenantIDEQ(tid))
	}

	if err := q.GroupBy(stockmoveline.FieldCreatedAt).
		Aggregate(
			ent.As(cogsSumExpr, "total"),
		).
		Scan(ctx, &rows); err != nil {
		r.log.Errorf("cogs by month query failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("cogs query failed")
	}

	out := make([]CogsRow, 0, len(rows))
	for _, row := range rows {
		if row.CreatedAt == nil {
			continue
		}
		out = append(out, CogsRow{
			Month: row.CreatedAt.Format("2006-01"),
			Total: row.Total,
		})
	}
	return out, nil
}

// cogsSumExpr Generate the raw SQL expression SUM(executed_quantity * unit_cost),
// assembling quoted column names with s.C (modeled after payable's outstandingBalanceSum pattern).
func cogsSumExpr(s *sql.Selector) string {
	return fmt.Sprintf("SUM(COALESCE(%s,0) * COALESCE(%s,0))",
		s.C(stockmoveline.FieldExecutedQuantity), s.C(stockmoveline.FieldUnitCost))
}

