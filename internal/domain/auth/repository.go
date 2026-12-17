package authdomain

import (
	"context"
	"uuid"

	"gohat/internal/provider/db"
	"gohat/internal/provider/db/sqlc"

	"github.com/jackc/pgx/v5"
)

type repository struct {
	*db.BaseRepository
}

func NewRepository(baseRepo *db.BaseRepository) *repository {
	return &repository{
		BaseRepository: baseRepo,
	}
}

func (r *repository) GetOrCreateUser(
	ctx context.Context,
	params sqlc.GetOrCreateUserWithGoogleIDParams,
) (sqlc.User, error) {
	return r.GetQueries(nil).GetOrCreateUserWithGoogleID(ctx, params)
}

func (r *repository) CreateSession(
	ctx context.Context,
	tx pgx.Tx,
	params sqlc.CreateSessionParams,
) (sqlc.Session, error) {
	return r.GetQueries(tx).CreateSession(ctx, params)
}

func (r *repository) GetSession(
	ctx context.Context,
	tx pgx.Tx,
	sessionID uuid.UUID,
) (sqlc.Session, error) {
	return r.GetQueries(tx).GetSession(ctx, sessionID)
}

func (r *repository) DeleteSession(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID) error {
	return r.GetQueries(tx).DeleteSession(ctx, sessionID)
}
