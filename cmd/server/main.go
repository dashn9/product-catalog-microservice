package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"

	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/services"

	// NOTE: Replace this stub import with the real generated package after running:
	//   protoc --go_out=gen --go-grpc_out=gen proto/product/v1/product_service.proto
	productv1 "product-catalog/gen/product/v1"
)

func main() {
	var (
		project  = flag.String("project", "test-project", "GCP project ID")
		instance = flag.String("instance", "test-instance", "Spanner instance ID")
		database = flag.String("database", "product-catalog", "Spanner database ID")
		port     = flag.Int("port", 50051, "gRPC listen port")
	)
	flag.Parse()

	ctx := context.Background()

	dsn := fmt.Sprintf("projects/%s/instances/%s/databases/%s", *project, *instance, *database)
	spannerClient, err := spanner.NewClient(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to create Spanner client: %v", err)
	}
	defer spannerClient.Close()

	opts := &services.Options{
		SpannerClient: spannerClient,
		Clock:         clock.RealClock{},
	}

	handler := opts.ProductHandler()

	grpcServer := grpc.NewServer()

	// NOTE: RegisterProductServiceServer is a no-op stub until proto is compiled.
	// After `make generate`, this call wires the real gRPC routing.
	productv1.RegisterProductServiceServer(grpcServer, handler)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on :%d", *port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
