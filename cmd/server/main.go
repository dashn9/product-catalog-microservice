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
	"product-catalog/internal/pkg/config"
	"product-catalog/internal/services"

	productv1 "product-catalog/proto/product/v1/pb"
)

func main() {
	config.Load()

	var (
		project  = flag.String("project", config.EnvOr("SPANNER_PROJECT", "test-project"), "GCP project ID")
		instance = flag.String("instance", config.EnvOr("SPANNER_INSTANCE", "test-instance"), "Spanner instance ID")
		database = flag.String("database", config.EnvOr("SPANNER_DATABASE", "product-catalog"), "Spanner database ID")
		port     = flag.Int("port", config.EnvIntOr("PORT", 50051), "gRPC listen port")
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

	// NOTE: running without TLS. In production, supply a certificate and key via
	// grpc.Creds(credentials.NewTLS(...)) and load them with tls.LoadX509KeyPair.
	grpcServer := grpc.NewServer()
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
