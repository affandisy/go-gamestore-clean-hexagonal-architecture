package usecase

import (
	"context"
	"gamestore/internal/domain"
	"gamestore/internal/ports"
)

type CategoryService struct {
	Categories ports.CategoryRepository
}

func (s *CategoryService) Create(ctx context.Context, c *domain.Category) (int64, error) {
	return s.Categories.Create(ctx, c)
}

func (s *CategoryService) Update(ctx context.Context, c *domain.Category) error {
	return s.Categories.Update(ctx, c)
}

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	return s.Categories.Delete(ctx, id)
}

func (s *CategoryService) GetByID(ctx context.Context, id int64) (*domain.Category, error) {
	return s.Categories.GetByID(ctx, id)
}

func (s *CategoryService) List(ctx context.Context, limit, offset int) ([]domain.Category, error) {
	return s.Categories.List(ctx, limit, offset)
}
