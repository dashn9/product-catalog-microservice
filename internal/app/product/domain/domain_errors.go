package domain

import (
	"google.golang.org/grpc/codes"
)

// ErrorType is a stable machine-readable identifier included in every DomainError.
type ErrorType string

// DomainError carries a stable type, and gRPC code.
// Transport handlers read these directly — no mapping switch needed.
type DomainError struct {
	Type     ErrorType
	httpCode int
	grpcCode codes.Code
	message  string
}

func (e *DomainError) Error() string        { return e.message }
func (e *DomainError) GRPCCode() codes.Code { return e.grpcCode }

func newErr(typ ErrorType, grpcCode codes.Code, msg string) *DomainError {
	return &DomainError{Type: typ, grpcCode: grpcCode, message: msg}
}

var (
	ErrProductNotFound           = newErr("ERR_PRODUCT_NOT_FOUND", codes.NotFound, "product not found")
	ErrProductNotActive          = newErr("ERR_PRODUCT_NOT_ACTIVE", codes.FailedPrecondition, "product is not active")
	ErrProductAlreadyActive      = newErr("ERR_PRODUCT_ALREADY_ACTIVE", codes.AlreadyExists, "product is already active")
	ErrProductAlreadyInactive    = newErr("ERR_PRODUCT_ALREADY_INACTIVE", codes.AlreadyExists, "product is already inactive")
	ErrProductArchived           = newErr("ERR_PRODUCT_ARCHIVED", codes.FailedPrecondition, "product is archived")
	ErrInvalidDiscountPeriod     = newErr("ERR_INVALID_DISCOUNT_PERIOD", codes.InvalidArgument, "discount end date must be after start date")
	ErrDiscountNotValidNow       = newErr("ERR_DISCOUNT_NOT_VALID_NOW", codes.FailedPrecondition, "discount is not valid at the current time")
	ErrInvalidDiscountPercentage = newErr("ERR_INVALID_DISCOUNT_PERCENTAGE", codes.InvalidArgument, "discount percentage must be > 0 and < 100")
	ErrInvalidMoneyFormat        = newErr("ERR_INVALID_MONEY_FORMAT", codes.InvalidArgument, "invalid price: expected decimal string e.g. \"19.99\"")
	ErrNegativeMoneyAmount       = newErr("ERR_NEGATIVE_MONEY_AMOUNT", codes.InvalidArgument, "money amount cannot be negative")
	ErrProductNameRequired       = newErr("ERR_PRODUCT_NAME_REQUIRED", codes.InvalidArgument, "product name is required")
	ErrProductCategoryRequired   = newErr("ERR_PRODUCT_CATEGORY_REQUIRED", codes.InvalidArgument, "product category is required")
	ErrBasePriceRequired         = newErr("ERR_BASE_PRICE_REQUIRED", codes.InvalidArgument, "base price is required")
	ErrNoActiveDiscount          = newErr("ERR_NO_ACTIVE_DISCOUNT", codes.NotFound, "product has no active discount")
)

// AsDomainError unwraps err into *DomainError if possible.
func AsDomainError(err error) (*DomainError, bool) {
	if err == nil {
		return nil, false
	}
	de, ok := err.(*DomainError)
	return de, ok
}
