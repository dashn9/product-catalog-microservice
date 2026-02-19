package m_product

// Column name constants for the products table.
const (
	Table = "products"

	ProductID         = "product_id"
	Name              = "name"
	Description       = "description"
	Category          = "category"
	BasePrice         = "base_price"
	DiscountPercent   = "discount_percent"
	DiscountStartDate = "discount_start_date"
	DiscountEndDate   = "discount_end_date"
	Status            = "status"
	CreatedAt         = "created_at"
	UpdatedAt         = "updated_at"
	ArchivedAt        = "archived_at"
)

var AllColumns = []string{
	ProductID, Name, Description, Category,
	BasePrice,
	DiscountPercent, DiscountStartDate, DiscountEndDate,
	Status, CreatedAt, UpdatedAt, ArchivedAt,
}
