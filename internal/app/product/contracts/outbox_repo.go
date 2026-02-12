package contracts

import (
	"cloud.google.com/go/spanner"
	"product-catalog-service/internal/app/product/domain"
)

type OutboxRepository interface {
	InsertMut(event domain.DomainEvent, metadata map[string]interface{}) *spanner.Mutation
}
