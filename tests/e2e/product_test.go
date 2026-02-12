package e2e

import (
	"context"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/services"
	"product-catalog-service/internal/app/product/usecases/create_product"
	"product-catalog-service/internal/app/product/usecases/activate_product"
	"product-catalog-service/internal/app/product/usecases/apply_discount"
)

func setupTest(t *testing.T) (*spanner.Client, *services.Options, context.Context) {
	ctx := context.Background()

	emulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
	if emulatorHost == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set, skipping E2E tests")
	}

	projectID := getEnvOrDefault("SPANNER_PROJECT_ID", "test-project")
	instanceID := getEnvOrDefault("SPANNER_INSTANCE_ID", "test-instance")
	databaseID := getEnvOrDefault("SPANNER_DATABASE_ID", "product-catalog")

	dbPath := "projects/" + projectID + "/instances/" + instanceID + "/databases/" + databaseID

	client, err := spanner.NewClient(ctx, dbPath)
	require.NoError(t, err)

	opts := services.NewOptions(client)

	return client, opts, ctx
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func TestProductCreationFlow(t *testing.T) {
	client, opts, ctx := setupTest(t)
	defer client.Close()

	req := create_product.Request{
		Name:                 "Test Laptop",
		Description:          "A high-performance laptop for testing",
		Category:             "Electronics",
		BasePriceNumerator:   99900,
		BasePriceDenominator: 100,
	}

	productID, err := opts.Commands.CreateProduct.Execute(ctx, req)
	require.NoError(t, err)
	require.NotEmpty(t, productID)

	product, err := opts.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Test Laptop", product.Name)
	assert.Equal(t, "Electronics", product.Category)
	assert.Equal(t, "999.00", product.BasePrice)
	assert.Equal(t, "inactive", product.Status)

	// Verify outbox event
	events := getOutboxEvents(t, client, ctx, productID)
	require.GreaterOrEqual(t, len(events), 1)
	assert.Equal(t, "product.created", events[0].EventType)
}

func TestDiscountApplicationFlow(t *testing.T) {
	client, opts, ctx := setupTest(t)
	defer client.Close()

	// Create product
	createReq := create_product.Request{
		Name:                 "Discounted Product",
		Description:          "Product for discount testing",
		Category:             "Electronics",
		BasePriceNumerator:   100000,
		BasePriceDenominator: 100,
	}

	productID, err := opts.Commands.CreateProduct.Execute(ctx, createReq)
	require.NoError(t, err)

	// Activate product
	activateReq := activate_product.Request{ProductID: productID}
	err = opts.Commands.ActivateProduct.Execute(ctx, activateReq)
	require.NoError(t, err)

	// Apply 20% discount
	now := time.Now()
	discountReq := apply_discount.Request{
		ProductID:       productID,
		DiscountPercent: "20.00",
		StartDate:       now.Add(-1 * time.Hour),
		EndDate:         now.Add(24 * time.Hour),
	}

	err = opts.Commands.ApplyDiscount.Execute(ctx, discountReq)
	require.NoError(t, err)

	// Verify effective price
	product, err := opts.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "1000.00", product.BasePrice)
	assert.Equal(t, "800.00", product.EffectivePrice) // 20% off
	assert.NotNil(t, product.Discount)
	assert.Equal(t, "20.00", product.Discount.Percent)
}

func TestBusinessRuleValidation(t *testing.T) {
	client, opts, ctx := setupTest(t)
	defer client.Close()

	// Create inactive product
	createReq := create_product.Request{
		Name:                 "Inactive Product",
		Description:          "Testing business rules",
		Category:             "Electronics",
		BasePriceNumerator:   50000,
		BasePriceDenominator: 100,
	}

	productID, err := opts.Commands.CreateProduct.Execute(ctx, createReq)
	require.NoError(t, err)

	// Try to apply discount to inactive product
	now := time.Now()
	discountReq := apply_discount.Request{
		ProductID:       productID,
		DiscountPercent: "10.00",
		StartDate:       now,
		EndDate:         now.Add(24 * time.Hour),
	}

	err = opts.Commands.ApplyDiscount.Execute(ctx, discountReq)
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func getOutboxEvents(t *testing.T, client *spanner.Client, ctx context.Context, aggregateID string) []OutboxEvent {
	stmt := spanner.Statement{
		SQL: `SELECT event_id, event_type, aggregate_id, status, created_at 
		      FROM outbox_events 
		      WHERE aggregate_id = @aggregate_id 
		      ORDER BY created_at`,
		Params: map[string]interface{}{
			"aggregate_id": aggregateID,
		},
	}

	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var events []OutboxEvent
	err := iter.Do(func(row *spanner.Row) error {
		var event OutboxEvent
		if err := row.Columns(&event.EventID, &event.EventType, &event.AggregateID, &event.Status, &event.CreatedAt); err != nil {
			return err
		}
		events = append(events, event)
		return nil
	})

	require.NoError(t, err)
	return events
}

type OutboxEvent struct {
	EventID     string
	EventType   string
	AggregateID string
	Status      string
	CreatedAt   time.Time
}
