package apply_discount

import (
	"cloud.google.com/go/spanner"
	"context"
	"github.com/google/uuid"
	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
	"time"
)

type Request struct {
	ProductID       string
	DiscountPercent string
	StartDate       time.Time
	EndDate         time.Time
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

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	discount, err := domain.NewDiscount(req.DiscountPercent, req.StartDate, req.EndDate)
	if err != nil {
		return err
	}

	if err := product.ApplyDiscount(discount, it.clock.Now()); err != nil {
		return err
	}

	var mutations []*spanner.Mutation

	if mut := it.repo.UpdateMut(product); mut != nil {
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

	return it.committer.Apply(ctx, mutations)
}
