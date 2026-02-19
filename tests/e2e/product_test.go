package e2e_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"product-catalog/internal/app/product/domain"
	"product-catalog/internal/app/product/queries/get_product"
	"product-catalog/internal/app/product/queries/list_products"
	"product-catalog/internal/app/product/repo"
	"product-catalog/internal/app/product/usecases/activate_product"
	"product-catalog/internal/app/product/usecases/apply_discount"
	"product-catalog/internal/app/product/usecases/create_product"
	"product-catalog/internal/app/product/usecases/deactivate_product"
	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/pkg/committer"
	"product-catalog/internal/pkg/config"
)

type testEnv struct {
	client          *spanner.Client
	createProduct   *create_product.Interactor
	activateProduct *activate_product.Interactor
	deactivate      *deactivate_product.Interactor
	applyDiscount   *apply_discount.Interactor
	getProduct      *get_product.Query
	listProducts    *list_products.Query
	clk             clock.Clock
}

func setupTestEnv(t *testing.T) (*testEnv, func()) {
	t.Helper()

	config.Load()

	if config.EnvOr("SPANNER_EMULATOR_HOST", "") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set — skipping E2E test")
	}

	project := config.EnvOr("SPANNER_PROJECT", "test-project")
	inst := config.EnvOr("SPANNER_INSTANCE", "test-instance")
	db := config.EnvOr("SPANNER_DATABASE", "product-catalog")

	dsn := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, inst, db)

	ctx := context.Background()
	client, err := spanner.NewClient(ctx, dsn)
	require.NoError(t, err)

	clk := clock.StaticClock{T: time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC)}

	truncateAll(t, client)

	r := repo.NewProductRepo(client)
	out := repo.NewOutboxRepo()
	c := committer.New(client)
	rm := repo.NewReadModel(client, clk)

	env := &testEnv{
		client:          client,
		createProduct:   create_product.New(r, out, c, clk),
		activateProduct: activate_product.New(r, out, c, clk),
		deactivate:      deactivate_product.New(r, out, c, clk),
		applyDiscount:   apply_discount.New(r, out, c, clk),
		getProduct:      get_product.New(rm),
		listProducts:    list_products.New(rm),
		clk:             clk,
	}

	cleanup := func() { client.Close() }

	return env, cleanup
}

// --- Tests ---

func TestCreateProductFlow(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	id, err := env.createProduct.Execute(ctx, create_product.Request{
		Name:                 "Test Widget",
		Description:          "A fine widget",
		Category:             "widgets",
		BasePriceNumerator:   1999,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, id)

	product, err := env.getProduct.Execute(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, "widgets", product.Category)
	assert.Equal(t, "19.99", product.BasePrice)
	assert.Equal(t, string(domain.ProductStatusDraft), product.Status)

	events := readOutboxEvents(t, env.client, id)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0])
}

func TestActivateDeactivateFlow(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	id := mustCreateProduct(t, env, "Gadget", "gadgets", 999, 100)

	err := env.activateProduct.Execute(ctx, activate_product.Request{ProductID: id})
	require.NoError(t, err)

	p, err := env.getProduct.Execute(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusActive), p.Status)

	err = env.deactivate.Execute(ctx, deactivate_product.Request{ProductID: id})
	require.NoError(t, err)

	p, err = env.getProduct.Execute(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusInactive), p.Status)
}

func TestDiscountApplicationFlow(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	id := mustCreateProduct(t, env, "Premium Widget", "widgets", 10000, 100)
	mustActivate(t, env, id)

	clkTime := env.clk.Now()
	err := env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:       id,
		DiscountPercent: "20",
		StartDate:       clkTime.Add(-24 * time.Hour),
		EndDate:         clkTime.Add(24 * time.Hour),
	})
	require.NoError(t, err)

	p, err := env.getProduct.Execute(ctx, id)
	require.NoError(t, err)
	assert.True(t, p.HasDiscount)
	assert.Equal(t, "80.00", p.EffectivePrice) // 100 - 20% = 80
}

func TestDiscountOnInactiveProductFails(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	id := mustCreateProduct(t, env, "Draft Widget", "widgets", 1000, 100)

	clkTime := env.clk.Now()
	err := env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:       id,
		DiscountPercent: "10",
		StartDate:       clkTime.Add(-time.Hour),
		EndDate:         clkTime.Add(time.Hour),
	})

	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestListProductsFilter(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	id1 := mustCreateProduct(t, env, "Widget A", "widgets", 500, 100)
	id2 := mustCreateProduct(t, env, "Gadget B", "gadgets", 600, 100)
	mustActivate(t, env, id1)
	mustActivate(t, env, id2)

	result, err := env.listProducts.Execute(ctx, list_products.Request{Category: "widgets", Limit: 10})
	require.NoError(t, err)
	require.Len(t, result.Products, 1)
	assert.Equal(t, "Widget A", result.Products[0].Name)
}

func TestActivateAlreadyActiveFails(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	id := mustCreateProduct(t, env, "Widget", "widgets", 100, 100)
	mustActivate(t, env, id)

	err := env.activateProduct.Execute(ctx, activate_product.Request{ProductID: id})
	assert.ErrorIs(t, err, domain.ErrProductAlreadyActive)
}

// --- Helpers ---

func mustCreateProduct(t *testing.T, env *testEnv, name, category string, numerator, denominator int64) string {
	t.Helper()
	id, err := env.createProduct.Execute(context.Background(), create_product.Request{
		Name:                 name,
		Category:             category,
		BasePriceNumerator:   numerator,
		BasePriceDenominator: denominator,
	})
	require.NoError(t, err)
	return id
}

func mustActivate(t *testing.T, env *testEnv, id string) {
	t.Helper()
	err := env.activateProduct.Execute(context.Background(), activate_product.Request{ProductID: id})
	require.NoError(t, err)
}

func truncateAll(t *testing.T, client *spanner.Client) {
	t.Helper()
	_, err := client.Apply(context.Background(), []*spanner.Mutation{
		spanner.Delete("products", spanner.AllKeys()),
		spanner.Delete("outbox_events", spanner.AllKeys()),
	})
	require.NoError(t, err)
}

func readOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []string {
	t.Helper()
	ctx := context.Background()
	stmt := spanner.Statement{
		SQL:    `SELECT event_type FROM outbox_events WHERE aggregate_id = @id ORDER BY created_at`,
		Params: map[string]interface{}{"id": aggregateID},
	}
	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var types []string
	for {
		row, err := iter.Next()
		if err != nil {
			break
		}
		var et string
		if err := row.Columns(&et); err == nil {
			types = append(types, et)
		}
	}
	return types
}

