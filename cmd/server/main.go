package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"
	"product-catalog-service/internal/services"
	productgrpc "product-catalog-service/internal/transport/grpc/product"
	productv1 "product-catalog-service/proto/product/v1"
)

func main() {
	ctx := context.Background()

	projectID := getEnv("SPANNER_PROJECT_ID", "test-project")
	instanceID := getEnv("SPANNER_INSTANCE_ID", "test-instance")
	databaseID := getEnv("SPANNER_DATABASE_ID", "product-catalog")
	emulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")

	dbPath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", projectID, instanceID, databaseID)

	if emulatorHost != "" {
		log.Printf("Using Spanner emulator at %s", emulatorHost)
	}

	client, err := spanner.NewClient(ctx, dbPath)
	if err != nil {
		log.Fatalf("Failed to create Spanner client: %v", err)
	}
	defer client.Close()

	opts := services.NewOptions(client)

	port := getEnv("PORT", "50051")
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	
	// Register gRPC handlers
	productHandler := productgrpc.NewProductHandler(opts)
	productv1.RegisterProductServiceServer(grpcServer, productHandler)

	log.Printf("Server listening on port %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
