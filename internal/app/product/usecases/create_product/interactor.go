package create_product

import (
	"cloud.google.com/go/spanner"
	"context"
	"github.com/google/uuid"
	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

type Request struct {
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
}

type Interactor struct {
	repo       contracts.ProductRepository
	outboxRepo contracts.OutboxRepository
	committer  committer.Committer
	clock      clock.Clock
}

func NewInteractor(repo contracts.ProductRepository, outboxRepo contracts.OutboxRepository, committer committer.Committer, clock clock.Clock) *Interactor {
	return &Interactor{
		repo:       repo,
		outboxRepo: outboxRepo,
		committer:  committer,
		clock:      clock,
	}
}

func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	productID := uuid.New().String()
	basePrice := domain.NewMoney(req.BasePriceNumerator, req.BasePriceDenominator)

	product, err := domain.NewProduct(productID, req.Name, req.Description, req.Category, basePrice, it.clock.Now())
	if err != nil {
		return "", err
	}

	var mutations []*spanner.Mutation

	if mut := it.repo.InsertMut(product); mut != nil {
		mutations = append(mutations, mut)
	}

	for _, event := range product.DomainEvents() {
		metadata := map[string]interface{}{
			"event_id": uuid.New().String(),
		}
		if outboxMut := it.outboxRepo.InsertMut(event, metadata); outboxMut != nil {
			mutations = append(mutations, outboxMut)
		}
	}

	if err := it.committer.Apply(ctx, mutations); err != nil {
		return "", err
	}

	return product.ID(), nil
}
