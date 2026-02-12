package product

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "product-catalog-service/proto/product/v1"
	"product-catalog-service/internal/services"
	"product-catalog-service/internal/app/product/usecases/create_product"
	"product-catalog-service/internal/app/product/usecases/update_product"
	"product-catalog-service/internal/app/product/usecases/activate_product"
	"product-catalog-service/internal/app/product/usecases/deactivate_product"
	"product-catalog-service/internal/app/product/usecases/apply_discount"
	"product-catalog-service/internal/app/product/usecases/remove_discount"
)

type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	opts *services.Options
}

func NewProductHandler(opts *services.Options) *ProductHandler {
	return &ProductHandler{opts: opts}
}

func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductReply, error) {
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	appReq := create_product.Request{
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		BasePriceNumerator:   req.BasePriceNumerator,
		BasePriceDenominator: req.BasePriceDenominator,
	}

	productID, err := h.opts.Commands.CreateProduct.Execute(ctx, appReq)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.CreateProductReply{ProductId: productID}, nil
}

func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductReply, error) {
	appReq := update_product.Request{
		ProductID:   req.ProductId,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	}

	if err := h.opts.Commands.UpdateProduct.Execute(ctx, appReq); err != nil {
		return nil, mapError(err)
	}

	return &pb.UpdateProductReply{}, nil
}

func (h *ProductHandler) ActivateProduct(ctx context.Context, req *pb.ActivateProductRequest) (*pb.ActivateProductReply, error) {
	appReq := activate_product.Request{ProductID: req.ProductId}

	if err := h.opts.Commands.ActivateProduct.Execute(ctx, appReq); err != nil {
		return nil, mapError(err)
	}

	return &pb.ActivateProductReply{}, nil
}

func (h *ProductHandler) DeactivateProduct(ctx context.Context, req *pb.DeactivateProductRequest) (*pb.DeactivateProductReply, error) {
	appReq := deactivate_product.Request{ProductID: req.ProductId}

	if err := h.opts.Commands.DeactivateProduct.Execute(ctx, appReq); err != nil {
		return nil, mapError(err)
	}

	return &pb.DeactivateProductReply{}, nil
}

func (h *ProductHandler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.ApplyDiscountReply, error) {
	appReq := apply_discount.Request{
		ProductID:       req.ProductId,
		DiscountPercent: req.DiscountPercent,
		StartDate:       time.Unix(req.StartDateUnix, 0),
		EndDate:         time.Unix(req.EndDateUnix, 0),
	}

	if err := h.opts.Commands.ApplyDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapError(err)
	}

	return &pb.ApplyDiscountReply{}, nil
}

func (h *ProductHandler) RemoveDiscount(ctx context.Context, req *pb.RemoveDiscountRequest) (*pb.RemoveDiscountReply, error) {
	appReq := remove_discount.Request{ProductID: req.ProductId}

	if err := h.opts.Commands.RemoveDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapError(err)
	}

	return &pb.RemoveDiscountReply{}, nil
}

func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductReply, error) {
	product, err := h.opts.Queries.GetProduct.Execute(ctx, req.ProductId)
	if err != nil {
		return nil, mapError(err)
	}

	reply := &pb.GetProductReply{
		ProductId:      product.ProductID,
		Name:           product.Name,
		Description:    product.Description,
		Category:       product.Category,
		BasePrice:      product.BasePrice,
		EffectivePrice: product.EffectivePrice,
		Status:         product.Status,
	}

	if product.Discount != nil {
		reply.Discount = &pb.DiscountInfo{
			Percent:       product.Discount.Percent,
			StartDateUnix: product.Discount.StartDate.Unix(),
			EndDateUnix:   product.Discount.EndDate.Unix(),
		}
	}

	return reply, nil
}

func (h *ProductHandler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsReply, error) {
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := 0
	// Simple pagination - in production use cursor-based

	products, err := h.opts.Queries.ListProducts.Execute(ctx, req.Category, pageSize, offset)
	if err != nil {
		return nil, mapError(err)
	}

	var summaries []*pb.ProductSummary
	for _, p := range products {
		summaries = append(summaries, &pb.ProductSummary{
			ProductId:      p.ProductID,
			Name:           p.Name,
			Category:       p.Category,
			EffectivePrice: p.EffectivePrice,
			Status:         p.Status,
		})
	}

	return &pb.ListProductsReply{
		Products:      summaries,
		NextPageToken: "",
	}, nil
}
