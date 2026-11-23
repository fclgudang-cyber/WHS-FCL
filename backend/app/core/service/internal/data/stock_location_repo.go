package data

import (
	"context"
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

	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// LocationRepo Inventory location repository (modeled after Odoo stock.location).
type LocationRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper *mapper.CopierMapper[inventoryV1.StockLocation, ent.StockLocation]

	repository *entCrud.Repository[
		ent.StockLocationQuery, ent.StockLocationSelect,
		ent.StockLocationCreate, ent.StockLocationCreateBulk,
		ent.StockLocationUpdate, ent.StockLocationUpdateOne,
		ent.StockLocationDelete,
		predicate.StockLocation,
		inventoryV1.StockLocation, ent.StockLocation,
	]
}

func NewLocationRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *LocationRepo {
	repo := &LocationRepo{
		log:       ctx.NewLoggerHelper("stock_location/repo/core-service"),
		entClient: entClient,
	}

	repo.init()

	return repo
}

func (r *LocationRepo) init() {
	r.mapper = mapper.NewCopierMapper[inventoryV1.StockLocation, ent.StockLocation]()

	r.repository = entCrud.NewRepository[
		ent.StockLocationQuery, ent.StockLocationSelect,
		ent.StockLocationCreate, ent.StockLocationCreateBulk,
		ent.StockLocationUpdate, ent.StockLocationUpdateOne,
		ent.StockLocationDelete,
		predicate.StockLocation,
		inventoryV1.StockLocation, ent.StockLocation,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
}

func (r *LocationRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().StockLocation.Query()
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

func (r *LocationRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*inventoryV1.ListLocationResponse, error) {
	if req == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().StockLocation.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &inventoryV1.ListLocationResponse{Total: 0, Items: nil}, nil
	}

	return &inventoryV1.ListLocationResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *LocationRepo) IsExist(ctx context.Context, id uint32) (bool, error) {
	exist, err := r.entClient.Client().StockLocation.Query().
		Where(stocklocation.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, inventoryV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *LocationRepo) Get(ctx context.Context, req *inventoryV1.GetLocationRequest) (*inventoryV1.StockLocation, error) {
	if req == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().StockLocation.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *inventoryV1.GetLocationRequest_Id:
		whereCond = append(whereCond, stocklocation.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

func (r *LocationRepo) Create(ctx context.Context, req *inventoryV1.CreateLocationRequest) (*inventoryV1.StockLocation, error) {
	if req == nil || req.Data == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().StockLocation.Create().
		SetNillableTenantID(req.Data.TenantId).
		SetNillableName(req.Data.Name).
		SetNillableRemark(req.Data.Remark).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	t, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("insert stock_location failed: %s", err.Error())
		return nil, inventoryV1.ErrorInternalServerError("insert stock_location failed")
	}

	return r.mapper.ToDTO(t), nil
}

func (r *LocationRepo) Update(ctx context.Context, req *inventoryV1.UpdateLocationRequest) (*inventoryV1.StockLocation, error) {
	if req == nil || req.Data == nil {
		return nil, inventoryV1.ErrorBadRequest("invalid parameter")
	}

	if req.GetAllowMissing() {
		exist, err := r.IsExist(ctx, req.GetId())
		if err != nil {
			return nil, err
		}
		if !exist {
			createReq := &inventoryV1.CreateLocationRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	builder := r.entClient.Client().Debug().StockLocation.UpdateOneID(req.GetId())
	builder.Where(stocklocation.IDEQ(req.GetId()))
	if hasTenant {
		builder.Where(stocklocation.TenantIDEQ(tid))
	}
	result, err := r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *inventoryV1.StockLocation) {
			builder.
				SetNillableName(req.Data.Name).
				SetNillableRemark(req.Data.Remark).
				SetUpdatedAt(time.Now())

			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(stocklocation.FieldID, req.GetId()))
		},
	)

	return result, err
}

func (r *LocationRepo) Delete(ctx context.Context, req *inventoryV1.DeleteLocationRequest) error {
	if req == nil {
		return inventoryV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	delBuilder := r.entClient.Client().StockLocation.Delete()
	delBuilder.Where(stocklocation.IDEQ(req.GetId()))
	if hasTenant {
		delBuilder.Where(stocklocation.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return inventoryV1.ErrorNotFound("stock_location not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return inventoryV1.ErrorInternalServerError("delete failed")
	}

	return nil
}

// GetLocationID Get a warehouse's receiving location ID (the INTERNAL location auto-created with the warehouse).
// Return only the ID, not the location object - the caller only needs the ID to set the move/picking's
// destination_location_id。
func (r *LocationRepo) GetLocationID(ctx context.Context, warehouseCode string) (uint32, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().StockLocation.Query().
		Where(stocklocation.WarehouseCodeEQ(warehouseCode), stocklocation.UsageEQ(stocklocation.UsageInternal))
	if hasTenant {
		q.Where(stocklocation.TenantIDEQ(tid))
	}
	loc, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, inventoryV1.ErrorNotFound("receiving location not found for warehouse")
		}
		return 0, inventoryV1.ErrorInternalServerError("query receiving location failed")
	}
	return loc.ID, nil
}

// GetSupplierLocationID Get the tenant's supplier location ID (source location of inbound moves).
// Exactly one location with usage=SUPPLIER per tenant.
func (r *LocationRepo) GetSupplierLocationID(ctx context.Context) (uint32, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().StockLocation.Query().
		Where(stocklocation.UsageEQ(stocklocation.UsageSupplier))
	if hasTenant {
		q.Where(stocklocation.TenantIDEQ(tid))
	}
	loc, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, inventoryV1.ErrorNotFound("supplier location not found for tenant")
		}
		return 0, inventoryV1.ErrorInternalServerError("query supplier location failed")
	}
	return loc.ID, nil
}

// GetCustomerLocationID Get the tenant's customer location ID (dest location of outbound moves).
// Exactly one location with usage=CUSTOMER per tenant.
func (r *LocationRepo) GetCustomerLocationID(ctx context.Context) (uint32, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().StockLocation.Query().
		Where(stocklocation.UsageEQ(stocklocation.UsageCustomer))
	if hasTenant {
		q.Where(stocklocation.TenantIDEQ(tid))
	}
	loc, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, inventoryV1.ErrorNotFound("customer location not found for tenant")
		}
		return 0, inventoryV1.ErrorInternalServerError("query customer location failed")
	}
	return loc.ID, nil
}

// GetUsageTx Query a location's usage value within a transaction. Validate uses this to check whether source/dest
// are virtual locations (SUPPLIER = virtual, no quant, skip quant write-back for that leg).
func (r *LocationRepo) GetUsageTx(
	ctx context.Context,
	tx *ent.Tx,
	locationID uint32,
) (inventoryV1.StockLocation_Usage, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	client := r.entClient.Client()
	if tx != nil {
		client = tx.Client()
	}
	q := client.StockLocation.Query().
		Where(stocklocation.IDEQ(locationID))
	if hasTenant {
		q.Where(stocklocation.TenantIDEQ(tid))
	}
	loc, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, inventoryV1.ErrorNotFound("location not found")
		}
		return 0, inventoryV1.ErrorInternalServerError("query location failed")
	}
	if loc.Usage == nil {
		return inventoryV1.StockLocation_INTERNAL, nil
	}
		switch *loc.Usage {
		case stocklocation.UsageSupplier:
				return inventoryV1.StockLocation_SUPPLIER, nil
		case stocklocation.UsageInternal:
				return inventoryV1.StockLocation_INTERNAL, nil
		case stocklocation.UsageCustomer:
				return inventoryV1.StockLocation_CUSTOMER, nil
		case stocklocation.UsageInventoryLoss:
				return inventoryV1.StockLocation_INVENTORY_LOSS, nil
		default:
				return inventoryV1.StockLocation_INTERNAL, nil
		}
}

// GetInventoryLossLocationID Get the tenant's inventory adjustment virtual location ID.
// Exactly one location with usage=INVENTORY_LOSS per tenant (source of stock gains / dest of stock losses).
func (r *LocationRepo) GetInventoryLossLocationID(ctx context.Context) (uint32, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().StockLocation.Query().
		Where(stocklocation.UsageEQ(stocklocation.UsageInventoryLoss))
	if hasTenant {
		q.Where(stocklocation.TenantIDEQ(tid))
	}
	loc, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, inventoryV1.ErrorNotFound("inventory loss location not found for tenant")
		}
		return 0, inventoryV1.ErrorInternalServerError("query inventory loss location failed")
	}
	return loc.ID, nil
}

// GetWarehouseCodeTx Query a location's warehouse_code within a transaction (the owning warehouse code of an INTERNAL
// location). SAGA triggers use this to resolve a source location ID back to a warehouse code, so
// notifyProcurement can build the biz_ref and re-query quant.
func (r *LocationRepo) GetWarehouseCodeTx(
	ctx context.Context,
	tx *ent.Tx,
	locationID uint32,
) (string, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := tx.StockLocation.Query().
		Where(stocklocation.IDEQ(locationID))
	if hasTenant {
		q.Where(stocklocation.TenantIDEQ(tid))
	}
	loc, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", inventoryV1.ErrorNotFound("location not found")
		}
		return "", inventoryV1.ErrorInternalServerError("query location failed")
	}
	if loc.WarehouseCode == nil {
		return "", nil
	}
	return *loc.WarehouseCode, nil
}

// CreateInternalLocation Create a warehouse's INTERNAL receiving location (called when the warehouse is created).
// Return the new location's ID for the caller to backfill warehouse.receiving_location_id.
func (r *LocationRepo) CreateInternalLocation(
	ctx context.Context,
	warehouseCode string,
) (uint32, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	usage := stocklocation.UsageInternal
	builder := r.entClient.Client().StockLocation.Create().
		SetUsage(usage).
		SetWarehouseCode(warehouseCode).
		SetName(warehouseCode + " receiving")
	if hasTenant {
		builder.SetTenantID(tid)
	}
	loc, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("create internal location for warehouse %s failed: %s", warehouseCode, err.Error())
		return 0, inventoryV1.ErrorInternalServerError("create internal location failed")
	}
	return loc.ID, nil
}

// CreateSupplierLocation Create a tenant's SUPPLIER virtual location (called at tenant initialization).
// Exactly one per tenant.
func (r *LocationRepo) CreateSupplierLocation(ctx context.Context) error {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	if !hasTenant {
		return inventoryV1.ErrorBadRequest("tenant context required for supplier location creation")
	}
	usage := stocklocation.UsageSupplier
	builder := r.entClient.Client().StockLocation.Create().
		SetUsage(usage).
		SetName("supplier location").
		SetTenantID(tid)
	_, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("create supplier location failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("create supplier location failed")
	}
	return nil
}

// CreateCustomerLocation Create a tenant's CUSTOMER virtual location (called at tenant initialization).
// Exactly one per tenant. Mirrors CreateSupplierLocation.
func (r *LocationRepo) CreateCustomerLocation(ctx context.Context) error {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	if !hasTenant {
		return inventoryV1.ErrorBadRequest("tenant context required for customer location creation")
	}
	usage := stocklocation.UsageCustomer
	builder := r.entClient.Client().StockLocation.Create().
		SetUsage(usage).
		SetName("customer location").
		SetTenantID(tid)
	_, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("create customer location failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("create customer location failed")
	}
	return nil
}

// CreateInventoryLossLocation Create a tenant's INVENTORY_LOSS adjustment virtual location
// (called at tenant initialization). Exactly one per tenant. Mirrors CreateSupplierLocation.
func (r *LocationRepo) CreateInventoryLossLocation(ctx context.Context) error {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	if !hasTenant {
		return inventoryV1.ErrorBadRequest("tenant context required for inventory loss location creation")
	}
	usage := stocklocation.UsageInventoryLoss
	builder := r.entClient.Client().StockLocation.Create().
		SetUsage(usage).
		SetName("inventory loss location").
		SetTenantID(tid)
	_, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("create inventory loss location failed: %s", err.Error())
		return inventoryV1.ErrorInternalServerError("create inventory loss location failed")
	}
	return nil
}

