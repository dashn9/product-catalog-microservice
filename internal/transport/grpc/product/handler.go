package product

import (
	"product-catalog/internal/app/product/queries/get_product"
	"product-catalog/internal/app/product/queries/list_products"
	"product-catalog/internal/app/product/usecases/activate_product"
	"product-catalog/internal/app/product/usecases/apply_discount"
	"product-catalog/internal/app/product/usecases/create_product"
	"product-catalog/internal/app/product/usecases/deactivate_product"
	"product-catalog/internal/app/product/usecases/remove_discount"
	"product-catalog/internal/app/product/usecases/update_product"
	productv1 "product-catalog/proto/product/v1/pb"
)

// Commands groups all write-side use case interactors.
type Commands struct {
	CreateProduct     *create_product.Interactor
	UpdateProduct     *update_product.Interactor
	ActivateProduct   *activate_product.Interactor
	DeactivateProduct *deactivate_product.Interactor
	ApplyDiscount     *apply_discount.Interactor
	RemoveDiscount    *remove_discount.Interactor
}

// Queries groups all read-side query handlers.
type Queries struct {
	GetProduct   *get_product.Query
	ListProducts *list_products.Query
}

// Handler implements productv1.ProductServiceServer.
// It is intentionally thin: validate → map → call use case / query → map response.
type Handler struct {
	productv1.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
}

func NewHandler(cmds Commands, qrys Queries) *Handler {
	return &Handler{commands: cmds, queries: qrys}
}
