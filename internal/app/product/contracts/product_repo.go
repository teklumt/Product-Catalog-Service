package contracts

import (
	"cloud.google.com/go/spanner"
	"context"
	"product-catalog-service/internal/app/product/domain"
)

type ProductRepository interface {
	InsertMut(p *domain.Product) *spanner.Mutation
	UpdateMut(p *domain.Product) *spanner.Mutation
	GetByID(ctx context.Context, id string) (*domain.Product, error)
}
