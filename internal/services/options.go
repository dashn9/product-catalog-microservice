package services

import (
	"cloud.google.com/go/spanner"

	"product-catalog/internal/app/product/queries/get_product"
	"product-catalog/internal/app/product/queries/list_products"
	"product-catalog/internal/app/product/repo"
	"product-catalog/internal/app/product/usecases/activate_product"
	"product-catalog/internal/app/product/usecases/apply_discount"
	"product-catalog/internal/app/product/usecases/create_product"
	"product-catalog/internal/app/product/usecases/deactivate_product"
	"product-catalog/internal/app/product/usecases/remove_discount"
	"product-catalog/internal/app/product/usecases/update_product"
	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/pkg/committer"
	grpcproduct "product-catalog/internal/transport/grpc/product"
)

// Options is the top-level dependency injection container.
// Construct it once in main and pass it to the gRPC server.
type Options struct {
	SpannerClient *spanner.Client
	Clock         clock.Clock
}

// ProductHandler wires all dependencies and returns the gRPC handler.
func (o *Options) ProductHandler() *grpcproduct.Handler {
	r := repo.NewProductRepo(o.SpannerClient)
	out := repo.NewOutboxRepo()
	c := committer.New(o.SpannerClient)
	rm := repo.NewReadModel(o.SpannerClient, o.Clock)

	return grpcproduct.NewHandler(
		grpcproduct.Commands{
			CreateProduct:     create_product.New(r, out, c, o.Clock),
			UpdateProduct:     update_product.New(r, out, c, o.Clock),
			ActivateProduct:   activate_product.New(r, out, c, o.Clock),
			DeactivateProduct: deactivate_product.New(r, out, c, o.Clock),
			ApplyDiscount:     apply_discount.New(r, out, c, o.Clock),
			RemoveDiscount:    remove_discount.New(r, out, c, o.Clock),
		},
		grpcproduct.Queries{
			GetProduct:   get_product.New(rm),
			ListProducts: list_products.New(rm),
		},
	)
}
