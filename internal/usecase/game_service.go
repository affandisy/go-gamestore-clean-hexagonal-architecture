package usecase

import (
	"context"
	"gamestore/internal/domain"
	"gamestore/internal/ports"
)

type GameService struct {
	Games ports.GameRepository
}

func (s *GameService) Create(ctx context.Context, g *domain.Game) (int64, error) {
	return s.Games.Create(ctx, g)
}

func (s *GameService) Update(ctx context.Context, g *domain.Game) error {
	return s.Games.Update(ctx, g)
}

func (s *GameService) Delete(ctx context.Context, id int64) error {
	return s.Games.Delete(ctx, id)
}

func (s *GameService) GetByID(ctx context.Context, id int64) (*domain.Game, error) {
	return s.Games.GetByID(ctx, id)
}

func (s *GameService) List(ctx context.Context, limit, offset int) ([]domain.Game, error) {
	return s.Games.List(ctx, limit, offset)
}
