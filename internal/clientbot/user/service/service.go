package service

import "context"

type TelegramUser struct {
	ID                    int32
	TgUserID              int64
	TgUsername            string
	FullName              string
	Lang                  string
	InitialPoints         int32
	InitialHikesCount     int32
	InitialDistanceKm     float64
	InitialElevationGainM int32
}

type Achievement struct {
	Name, Description string
	Value             int32
}

type Profile struct {
	TelegramUser
	Achievements    []Achievement
	CompletedEvents []string
}

type Repository interface {
	ListCompletedEvents(context.Context, int32) ([]string, error)
	ListUserAchievements(context.Context, int32) ([]Achievement, error)
	GetByID(ctx context.Context, id int32) (TelegramUser, error)
	UpsertTelegramUser(ctx context.Context, tgUser TelegramUser) (int32, error)
}

type Service interface {
	GetProfile(context.Context, TelegramUser) (Profile, error)
	GetByID(ctx context.Context, id int32) (TelegramUser, error)
	EnsureTelegramUser(ctx context.Context, tgUser TelegramUser) (int32, error)
}

type service struct {
	repo Repository
}

func New(r Repository) Service {
	return &service{repo: r}
}

func (s *service) GetByID(ctx context.Context, id int32) (TelegramUser, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) EnsureTelegramUser(ctx context.Context, tgUser TelegramUser) (int32, error) {
	return s.repo.UpsertTelegramUser(ctx, tgUser)
}

func (s *service) GetProfile(ctx context.Context, sender TelegramUser) (Profile, error) {
	id, err := s.EnsureTelegramUser(ctx, sender)
	if err != nil {
		return Profile{}, err
	}
	user, err := s.GetByID(ctx, id)
	if err != nil {
		return Profile{}, err
	}
	achievements, err := s.repo.ListUserAchievements(ctx, id)
	if err != nil {
		return Profile{}, err
	}
	events, err := s.repo.ListCompletedEvents(ctx, id)
	if err != nil {
		return Profile{}, err
	}
	return Profile{TelegramUser: user, CompletedEvents: events, Achievements: achievements}, nil
}
