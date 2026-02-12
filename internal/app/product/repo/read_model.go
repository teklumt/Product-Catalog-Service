package repo

import (
	"cloud.google.com/go/spanner"
	"context"
	"google.golang.org/api/iterator"
	"math/big"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/domain/services"
	"product-catalog-service/internal/app/product/queries/get_product"
	"product-catalog-service/internal/app/product/queries/list_products"
	"product-catalog-service/internal/models/m_product"
	"time"
)

type ProductReadModel struct {
	client            *spanner.Client
	pricingCalculator *services.PricingCalculator
}

func NewProductReadModel(client *spanner.Client) *ProductReadModel {
	return &ProductReadModel{
		client:            client,
		pricingCalculator: services.NewPricingCalculator(),
	}
}

func (rm *ProductReadModel) GetProduct(ctx context.Context, id string) (*get_product.ProductDTO, error) {
	row, err := rm.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, []string{
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt,
	})
	if err != nil {
		return nil, err
	}

	var data m_product.Data
	if err := row.ToStruct(&data); err != nil {
		return nil, err
	}

	basePrice := domain.NewMoney(data.BasePriceNumerator, data.BasePriceDenominator)

	var discount *domain.Discount
	var discountInfo *get_product.DiscountDTO
	if data.DiscountPercent != nil && data.DiscountStartDate != nil && data.DiscountEndDate != nil {
		discount, _ = domain.NewDiscount(*data.DiscountPercent, *data.DiscountStartDate, *data.DiscountEndDate)
		discountInfo = &get_product.DiscountDTO{
			Percent:   *data.DiscountPercent,
			StartDate: *data.DiscountStartDate,
			EndDate:   *data.DiscountEndDate,
		}
	}

	effectivePrice := rm.pricingCalculator.CalculateEffectivePrice(basePrice, discount, time.Now())

	return &get_product.ProductDTO{
		ProductID:      data.ProductID,
		Name:           data.Name,
		Description:    data.Description,
		Category:       data.Category,
		BasePrice:      basePrice.String(),
		EffectivePrice: effectivePrice.String(),
		Status:         data.Status,
		Discount:       discountInfo,
	}, nil
}

func (rm *ProductReadModel) ListProducts(ctx context.Context, category *string, limit int, offset int) ([]*list_products.ProductSummaryDTO, error) {
	query := `SELECT product_id, name, category, base_price_numerator, base_price_denominator, 
		discount_percent, discount_start_date, discount_end_date, status 
		FROM products WHERE status = @status`
	
	params := map[string]interface{}{
		"status": string(domain.ProductStatusActive),
	}

	if category != nil {
		query += ` AND category = @category`
		params["category"] = *category
	}

	query += ` ORDER BY name LIMIT @limit OFFSET @offset`
	params["limit"] = limit
	params["offset"] = offset

	stmt := spanner.Statement{
		SQL:    query,
		Params: params,
	}

	iter := rm.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var results []*list_products.ProductSummaryDTO

	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var productID, name, category, status string
		var numerator, denominator int64
		var discountPercent *string
		var discountStartDate, discountEndDate *time.Time

		if err := row.Columns(&productID, &name, &category, &numerator, &denominator,
			&discountPercent, &discountStartDate, &discountEndDate, &status); err != nil {
			return nil, err
		}

		basePrice := domain.NewMoney(numerator, denominator)

		var discount *domain.Discount
		if discountPercent != nil && discountStartDate != nil && discountEndDate != nil {
			discount, _ = domain.NewDiscount(*discountPercent, *discountStartDate, *discountEndDate)
		}

		effectivePrice := rm.pricingCalculator.CalculateEffectivePrice(basePrice, discount, time.Now())

		results = append(results, &list_products.ProductSummaryDTO{
			ProductID:      productID,
			Name:           name,
			Category:       category,
			EffectivePrice: effectivePrice.String(),
			Status:         status,
		})
	}

	return results, nil
}
