package repository

import (
	"context"
	"strings"

	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/user/service"
	sqlc "github.com/boris-guzeev/aktiv-hike-bot/internal/db/sqlc/client"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/logger"
	"github.com/jackc/pgx/v5/pgtype"
)

type repository struct {
	queries *sqlc.Queries
}

func New(q *sqlc.Queries) service.Repository {
	return &repository{queries: q}
}

func (r *repository) GetByID(ctx context.Context, id int32) (service.TelegramUser, error) {
	rawUser, err := r.queries.GetTelegramUserByID(ctx, id)
	if err != nil {
		return service.TelegramUser{}, logger.WrapError(err)
	}
	distance, err := rawUser.InitialDistanceKm.Float64Value()
	if err != nil {
		return service.TelegramUser{}, logger.WrapError(err)
	}

	return service.TelegramUser{
		ID:                    rawUser.ID,
		TgUserID:              rawUser.TgUserID,
		TgUsername:            rawUser.TgUsername.String,
		FullName:              rawUser.FullName.String,
		InitialPoints:         rawUser.InitialPoints,
		InitialHikesCount:     rawUser.InitialHikesCount,
		InitialDistanceKm:     distance.Float64,
		InitialElevationGainM: rawUser.InitialElevationGainM,
	}, nil
}

func (r *repository) UpsertTelegramUser(ctx context.Context, tgUser service.TelegramUser) (int32, error) {
	id, err := r.queries.UpsertTelegramUser(ctx, sqlc.UpsertTelegramUserParams{
		TgUserID:   tgUser.TgUserID,
		TgUsername: toPgText(tgUser.TgUsername),
		FullName:   toPgText(tgUser.FullName),
	})
	if err != nil {
		return 0, logger.WrapError(err)
	}

	return id, nil
}

// TODO: вынести отдельно в utils
func toPgText(s string) pgtype.Text {
	s = strings.TrimSpace(s)
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}

func toPgInt4(i int32) pgtype.Int4 {
	return pgtype.Int4{Int32: i, Valid: true}
}

func (r *repository) ListUserAchievements(ctx context.Context, id int32) ([]service.Achievement, error) {
	rows, err := r.queries.ListUserAchievements(ctx, id)
	if err != nil {
		return nil, logger.WrapError(err)
	}
	items := make([]service.Achievement, 0, len(rows))
	for _, row := range rows {
		items = append(items, service.Achievement{Name: row.Name, Description: row.Description, Value: row.Value.Int32})
	}
	return items, nil
}
