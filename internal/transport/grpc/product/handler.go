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

// Handler implements productv1.ProductServiceServer.
// It is intentionally thin: validate → map → call use case / query → map response.
type Handler struct {
	productv1.UnimplementedProductServiceServer
	createProduct    *create_product.Interactor
	updateProduct    *update_product.Interactor
	activateProduct  *activate_product.Interactor
	deactivateProduct *deactivate_product.Interactor
	applyDiscount    *apply_discount.Interactor
	removeDiscount   *remove_discount.Interactor
	getProduct       *get_product.Query
	listProducts     *list_products.Query
}

func NewHandler(
	create *create_product.Interactor,
	update *update_product.Interactor,
	activate *activate_product.Interactor,
	deactivate *deactivate_product.Interactor,
	applyDisc *apply_discount.Interactor,
	removeDisc *remove_discount.Interactor,
	get *get_product.Query,
	list *list_products.Query,
) *Handler {
	return &Handler{
		createProduct:     create,
		updateProduct:     update,
		activateProduct:   activate,
		deactivateProduct: deactivate,
		applyDiscount:     applyDisc,
		removeDiscount:    removeDisc,
		getProduct:        get,
		listProducts:      list,
	}
}
