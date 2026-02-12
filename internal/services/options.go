package services

import (
	"cloud.google.com/go/spanner"
	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/queries/get_product"
	"product-catalog-service/internal/app/product/queries/list_products"
	"product-catalog-service/internal/app/product/repo"
	"product-catalog-service/internal/app/product/usecases/activate_product"
	"product-catalog-service/internal/app/product/usecases/apply_discount"
	"product-catalog-service/internal/app/product/usecases/create_product"
	"product-catalog-service/internal/app/product/usecases/deactivate_product"
	"product-catalog-service/internal/app/product/usecases/remove_discount"
	"product-catalog-service/internal/app/product/usecases/update_product"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

type Options struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	CreateProduct      *create_product.Interactor
	UpdateProduct      *update_product.Interactor
	ActivateProduct    *activate_product.Interactor
	DeactivateProduct  *deactivate_product.Interactor
	ApplyDiscount      *apply_discount.Interactor
	RemoveDiscount     *remove_discount.Interactor
}

type Queries struct {
	GetProduct  *get_product.Query
	ListProducts *list_products.Query
}

func NewOptions(client *spanner.Client) *Options {
	clk := clock.NewRealClock()
	cmt := committer.NewSpannerCommitter(client)

	productRepo := repo.NewProductRepo(client)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewProductReadModel(client)

	return &Options{
		Commands: Commands{
			CreateProduct:     create_product.NewInteractor(productRepo, outboxRepo, cmt, clk),
			UpdateProduct:     update_product.NewInteractor(productRepo, outboxRepo, cmt, clk),
			ActivateProduct:   activate_product.NewInteractor(productRepo, outboxRepo, cmt, clk),
			DeactivateProduct: deactivate_product.NewInteractor(productRepo, outboxRepo, cmt, clk),
			ApplyDiscount:     apply_discount.NewInteractor(productRepo, outboxRepo, cmt, clk),
			RemoveDiscount:    remove_discount.NewInteractor(productRepo, outboxRepo, cmt, clk),
		},
		Queries: Queries{
			GetProduct:   get_product.NewQuery(readModel),
			ListProducts: list_products.NewQuery(readModel),
		},
	}
}

func (o *Options) ProductRepo(client *spanner.Client) contracts.ProductRepository {
	return repo.NewProductRepo(client)
}

func (o *Options) ReadModel(client *spanner.Client) contracts.ProductReadModel {
	return repo.NewProductReadModel(client)
}
