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

func (o *Options) committer() *committer.Committer {
	return committer.New(o.SpannerClient)
}

func (o *Options) productRepo() *repo.ProductRepo {
	return repo.NewProductRepo(o.SpannerClient)
}

func (o *Options) outboxRepo() *repo.OutboxRepo {
	return repo.NewOutboxRepo()
}

func (o *Options) readModel() *repo.SpannerReadModel {
	return repo.NewReadModel(o.SpannerClient)
}

// ProductHandler wires all dependencies and returns the gRPC handler.
func (o *Options) ProductHandler() *grpcproduct.Handler {
	r := o.productRepo()
	out := o.outboxRepo()
	c := o.committer()
	clk := o.Clock

	return grpcproduct.NewHandler(
		create_product.New(r, out, c, clk),
		update_product.New(r, out, c, clk),
		activate_product.New(r, out, c, clk),
		deactivate_product.New(r, out, c, clk),
		apply_discount.New(r, out, c, clk),
		remove_discount.New(r, out, c, clk),
		get_product.New(o.readModel()),
		list_products.New(o.readModel()),
	)
}
