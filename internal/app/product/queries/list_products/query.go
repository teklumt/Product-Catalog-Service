package list_products

import (
	"context"
	"product-catalog-service/internal/app/product/contracts"
)

type Query struct {
	readModel contracts.ProductReadModel
}

func NewQuery(readModel contracts.ProductReadModel) *Query {
	return &Query{readModel: readModel}
}

func (q *Query) Execute(ctx context.Context, category *string, pageSize int, offset int) ([]*ProductSummaryDTO, error) {
	return q.readModel.ListProducts(ctx, category, pageSize, offset)
}
