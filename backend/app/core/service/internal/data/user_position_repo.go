package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/userposition"

	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
)

type UserPositionRepo struct {
	log             *log.Helper
	entClient       *entCrud.EntClient[*ent.Client]
	statusConverter *mapper.EnumTypeConverter[identityV1.UserPosition_Status, userposition.Status]
}

func NewUserPositionRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *UserPositionRepo {
	return &UserPositionRepo{
		log:       ctx.NewLoggerHelper("user-position/repo/core-service"),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.UserPosition_Status, userposition.Status](
			identityV1.UserPosition_Status_name,
			identityV1.UserPosition_Status_value,
		),
	}
}

// CleanRelationsByUserID delete all position associations of a user
func (r *UserPositionRepo) CleanRelationsByUserID(ctx context.Context, tx *ent.Tx, userID uint32) error {
	if userID == 0 {
		return nil
	}

	if _, err := tx.UserPosition.Delete().
		Where(
			userposition.UserIDEQ(userID),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user positions failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("delete old user positions failed")
	}
	return nil
}

// CleanRelationsByUserIDs delete all position associations of multiple users
func (r *UserPositionRepo) CleanRelationsByUserIDs(ctx context.Context, tx *ent.Tx, userIDs []uint32) error {
	if len(userIDs) == 0 {
		return nil
	}

	if _, err := tx.UserPosition.Delete().
		Where(
			userposition.UserIDIn(userIDs...),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user positions by user ids failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("delete old user positions by user ids failed")
	}
	return nil
}

// CleanRelationsByPositionID delete all user associations of a position
func (r *UserPositionRepo) CleanRelationsByPositionID(ctx context.Context, tx *ent.Tx, positionID uint32) error {
	if positionID == 0 {
		return nil
	}

	if _, err := tx.UserPosition.Delete().
		Where(
			userposition.PositionIDEQ(positionID),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user positions by position id failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("delete old user positions by position id failed")
	}
	return nil
}

// CleanRelationsByPositionIDs delete all user associations of multiple positions
func (r *UserPositionRepo) CleanRelationsByPositionIDs(ctx context.Context, tx *ent.Tx, positionIDs []uint32) error {
	if len(positionIDs) == 0 {
		return nil
	}

	if _, err := tx.UserPosition.Delete().
		Where(
			userposition.PositionIDIn(positionIDs...),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user positions by position ids failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("delete old user positions by position ids failed")
	}
	return nil
}

// RemovePositionsFromUser remove positions from a user
func (r *UserPositionRepo) RemovePositionsFromUser(ctx context.Context, userID uint32, positionIDs []uint32) error {
	if len(positionIDs) == 0 || userID == 0 {
		return nil
	}

	_, err := r.entClient.Client().UserPosition.Delete().
		Where(
			userposition.And(
				userposition.UserIDEQ(userID),
				userposition.PositionIDIn(positionIDs...),
			),
		).
		Exec(ctx)
	if err != nil {
		r.log.Errorf("remove positions from user failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("remove positions from user failed")
	}
	return nil
}
func (r *UserPositionRepo) AssignUserPosition(
	ctx context.Context,
	tx *ent.Tx,
	data *identityV1.UserPosition,
) error {
	if data == nil {
		return nil
	}

	now := time.Now()

	rm := tx.UserPosition.
		Create().
		SetUserID(data.GetUserId()).
		SetPositionID(data.GetPositionId()).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableAssignedBy(data.AssignedBy).
		SetNillableAssignedAt(timeutil.TimestamppbToTime(data.AssignedAt)).
		SetNillableIsPrimary(data.IsPrimary).
		SetNillableStartAt(timeutil.TimestamppbToTime(data.StartAt)).
		SetNillableEndAt(timeutil.TimestamppbToTime(data.EndAt)).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(now)

	_, err := rm.Save(ctx)
	if err != nil {
		r.log.Errorf("assign position to user failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("assign position to user failed")
	}

	return nil
}

// AssignUserPositions assign positions to a user
func (r *UserPositionRepo) AssignUserPositions(
	ctx context.Context, tx *ent.Tx,
	userID uint32,
	datas []*identityV1.UserPosition,
) error {
	if len(datas) == 0 || userID == 0 {
		return nil
	}

	var err error

	// delete all old associations of the user
	if err = r.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		return identityV1.ErrorInternalServerError("clean old user positions failed")
	}

	now := time.Now()

	var userPositionCreates []*ent.UserPositionCreate
	for _, data := range datas {
		if data.StartAt == nil {
			data.StartAt = timeutil.TimeToTimestamppb(&now)
		}
		rm := tx.UserPosition.
			Create().
			SetNillableTenantID(data.TenantId).
			SetUserID(userID).
			SetPositionID(data.GetPositionId()).
			SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
			SetNillableAssignedBy(data.AssignedBy).
			SetNillableAssignedAt(timeutil.TimestamppbToTime(data.AssignedAt)).
			SetNillableIsPrimary(data.IsPrimary).
			SetNillableStartAt(timeutil.TimestamppbToTime(data.StartAt)).
			SetNillableEndAt(timeutil.TimestamppbToTime(data.EndAt)).
			SetNillableCreatedBy(data.CreatedBy).
			SetCreatedAt(now)
		userPositionCreates = append(userPositionCreates, rm)
	}

	_, err = tx.UserPosition.CreateBulk(userPositionCreates...).Save(ctx)
	if err != nil {
		r.log.Errorf("assign positions to user failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("assign positions to user failed")
	}

	return nil
}

// ListPositionIDs get a user's position IDs
func (r *UserPositionRepo) ListPositionIDs(ctx context.Context, userID uint32, excludeExpired bool) ([]uint32, error) {
	if userID == 0 {
		return []uint32{}, nil
	}

	q := r.entClient.Client().Debug().UserPosition.Query().
		Where(
			userposition.UserIDEQ(userID),
		)

	if excludeExpired {
		now := time.Now()
		q = q.Where(
			userposition.Or(
				userposition.EndAtIsNil(),
				userposition.EndAtGT(now),
			),
		)
	}

	intIDs, err := q.
		Select(userposition.FieldPositionID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query position ids by user id failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query position ids by user id failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// ListUserIDs get the user IDs associated with a position
func (r *UserPositionRepo) ListUserIDs(ctx context.Context, positionID uint32, excludeExpired bool) ([]uint32, error) {
	if positionID == 0 {
		return []uint32{}, nil
	}

	q := r.entClient.Client().UserPosition.Query().
		Where(
			userposition.PositionIDEQ(positionID),
		)

	if excludeExpired {
		now := time.Now()
		q = q.Where(
			userposition.Or(
				userposition.EndAtIsNil(),
				userposition.EndAtGT(now),
			),
		)
	}

	intIDs, err := q.
		Select(userposition.FieldUserID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query user ids by position id failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query user ids by position id failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// ListUserIDsByPositionIDs get the user IDs associated with multiple positions
func (r *UserPositionRepo) ListUserIDsByPositionIDs(ctx context.Context, positionIDs []uint32, excludeExpired bool) ([]uint32, error) {
	if len(positionIDs) == 0 {
		return nil, nil
	}

	q := r.entClient.Client().UserPosition.Query().
		Where(
			userposition.PositionIDIn(positionIDs...),
		)

	if excludeExpired {
		now := time.Now()
		q = q.Where(
			userposition.Or(
				userposition.EndAtIsNil(),
				userposition.EndAtGT(now),
			),
		)
	}

	intIDs, err := q.
		Select(userposition.FieldUserID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query user ids by position ids failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query user ids by position ids failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}
