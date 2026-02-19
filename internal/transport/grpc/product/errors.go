package product

import (
	"log"

	"google.golang.org/grpc/status"

	"product-catalog/internal/app/product/domain"
)

// mapDomainErrorToGRPC converts any error to a gRPC status error.
// Domain errors carry their gRPC code directly — no switch statement needed.
func mapDomainErrorToGRPC(err error) error {
	if de, ok := domain.AsDomainError(err); ok {
		return status.Error(de.GRPCCode(), de.Error())
	}

	// Unexpected infrastructure errors become Internal.
	log.Printf("ERROR internal error: %v", err)
	return status.Errorf(5 /* codes.Internal */, "internal error: %v", err)
}
