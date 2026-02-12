package get_product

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

func (q *Query) Execute(ctx context.Context, productID string) (*ProductDTO, error) {
	return q.readModel.GetProduct(ctx, productID)
}
