package repo

import (
	"cloud.google.com/go/spanner"
	"context"
	"math/big"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/models/m_product"
	"time"
)

type ProductRepo struct {
	client *spanner.Client
	model  *m_product.Model
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{
		client: client,
		model:  m_product.New(),
	}
}

func (r *ProductRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	data := map[string]interface{}{
		m_product.ProductID:            p.ID(),
		m_product.Name:                 p.Name(),
		m_product.Description:          p.Description(),
		m_product.Category:             p.Category(),
		m_product.BasePriceNumerator:   p.BasePrice().Numerator(),
		m_product.BasePriceDenominator: p.BasePrice().Denominator(),
		m_product.Status:               string(p.Status()),
		m_product.CreatedAt:            p.CreatedAt(),
		m_product.UpdatedAt:            p.UpdatedAt(),
	}

	if d := p.Discount(); d != nil {
		data[m_product.DiscountPercent] = d.Percentage()
		data[m_product.DiscountStartDate] = d.StartDate()
		data[m_product.DiscountEndDate] = d.EndDate()
	}

	return r.model.InsertMut(data)
}

func (r *ProductRepo) UpdateMut(p *domain.Product) *spanner.Mutation {
	updates := make(map[string]interface{})

	if p.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = p.Name()
	}

	if p.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = p.Description()
	}

	if p.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = p.Category()
	}

	if p.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(p.Status())
	}

	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			updates[m_product.DiscountPercent] = d.Percentage()
			updates[m_product.DiscountStartDate] = d.StartDate()
			updates[m_product.DiscountEndDate] = d.EndDate()
		} else {
			updates[m_product.DiscountPercent] = nil
			updates[m_product.DiscountStartDate] = nil
			updates[m_product.DiscountEndDate] = nil
		}
	}

	if len(updates) == 0 {
		return nil
	}

	updates[m_product.UpdatedAt] = time.Now()
	return r.model.UpdateMut(p.ID(), updates)
}

func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, []string{
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt,
	})
	if err != nil {
		if spanner.ErrCode(err) == spanner.ErrCode(spanner.ErrCode(spanner.ErrCode(1))) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	var data m_product.Data
	if err := row.ToStruct(&data); err != nil {
		return nil, err
	}

	basePrice := domain.NewMoney(data.BasePriceNumerator, data.BasePriceDenominator)

	var discount *domain.Discount
	if data.DiscountPercent != nil && data.DiscountStartDate != nil && data.DiscountEndDate != nil {
		discount, _ = domain.NewDiscount(*data.DiscountPercent, *data.DiscountStartDate, *data.DiscountEndDate)
	}

	return domain.LoadProduct(
		data.ProductID,
		data.Name,
		data.Description,
		data.Category,
		basePrice,
		discount,
		domain.ProductStatus(data.Status),
		data.CreatedAt,
		data.UpdatedAt,
	), nil
}
