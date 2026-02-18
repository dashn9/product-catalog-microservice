package e2e_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	databasepb "google.golang.org/genproto/googleapis/spanner/admin/database/v1"
	instancepb "google.golang.org/genproto/googleapis/spanner/admin/instance/v1"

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
)

// testEnv holds all wired-up dependencies for a test run.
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

// setupTestEnv connects to the Spanner emulator and returns a wired testEnv.
// Skips the test if SPANNER_EMULATOR_HOST is not set.
func setupTestEnv(t *testing.T) (*testEnv, func()) {
	t.Helper()

	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set — skipping E2E test")
	}

	project := envOrDefault("SPANNER_PROJECT", "test-project")
	inst := envOrDefault("SPANNER_INSTANCE", "test-instance")
	db := fmt.Sprintf("e2e_%d", time.Now().UnixNano()) // unique db per run

	ctx := context.Background()

	// Create instance (idempotent on emulator).
	if err := ensureInstance(ctx, project, inst); err != nil {
		t.Fatalf("ensure instance: %v", err)
	}

	// Create a fresh database for this test run.
	dsn := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, inst, db)
	if err := createDatabase(ctx, project, inst, db); err != nil {
		t.Fatalf("create database: %v", err)
	}

	client, err := spanner.NewClient(ctx, dsn)
	require.NoError(t, err)

	clk := clock.StaticClock{T: time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC)}

	r := repo.NewProductRepo(client)
	out := repo.NewOutboxRepo()
	c := committer.New(client)
	rm := repo.NewReadModel(client)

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

	cleanup := func() {
		client.Close()
		// NOTE: Drop the test database here via admin API if needed.
	}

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

	// Verify outbox event was written.
	events := readOutboxEvents(t, env.client, id)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0])
}

func TestActivateDeactivateFlow(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	id := mustCreateProduct(t, env, "Gadget", "gadgets", 999, 100)

	// Activate
	err := env.activateProduct.Execute(ctx, activate_product.Request{ProductID: id})
	require.NoError(t, err)

	p, err := env.getProduct.Execute(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusActive), p.Status)

	// Deactivate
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

	id := mustCreateProduct(t, env, "Premium Widget", "widgets", 10000, 100) // $100.00
	mustActivate(t, env, id)

	// 20% discount, valid from yesterday to tomorrow.
	clkTime := env.clk.Now()
	err := env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:          id,
		PercentNumerator:   20,
		PercentDenominator: 1,
		StartDate:          clkTime.Add(-24 * time.Hour),
		EndDate:            clkTime.Add(24 * time.Hour),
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

	// Product is in draft — not active.
	id := mustCreateProduct(t, env, "Draft Widget", "widgets", 1000, 100)

	clkTime := env.clk.Now()
	err := env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:          id,
		PercentNumerator:   10,
		PercentDenominator: 1,
		StartDate:          clkTime.Add(-time.Hour),
		EndDate:            clkTime.Add(time.Hour),
	})

	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestListProductsFilter(t *testing.T) {
	env, cleanup := setupTestEnv(t)
	defer cleanup()
	ctx := context.Background()

	// Create two active products in different categories.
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

func mustCreateProduct(t *testing.T, env *testEnv, name, category string, priceNum, priceDen int64) string {
	t.Helper()
	id, err := env.createProduct.Execute(context.Background(), create_product.Request{
		Name:                 name,
		Category:             category,
		BasePriceNumerator:   priceNum,
		BasePriceDenominator: priceDen,
	})
	require.NoError(t, err)
	return id
}

func mustActivate(t *testing.T, env *testEnv, id string) {
	t.Helper()
	err := env.activateProduct.Execute(context.Background(), activate_product.Request{ProductID: id})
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

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// ensureInstance creates the Spanner instance on the emulator if it doesn't exist.
func ensureInstance(ctx context.Context, project, inst string) error {
	ic, err := instance.NewInstanceAdminClient(ctx)
	if err != nil {
		return err
	}
	defer ic.Close()

	op, err := ic.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     fmt.Sprintf("projects/%s", project),
		InstanceId: inst,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", project),
			DisplayName: inst,
			NodeCount:   1,
		},
	})
	if err != nil {
		// Already exists is fine on emulator.
		return nil
	}
	_, err = op.Wait(ctx)
	return err
}

// createDatabase creates a new Spanner database and applies the schema.
func createDatabase(ctx context.Context, project, inst, db string) error {
	ddl, err := os.ReadFile("../../migrations/001_initial_schema.sql")
	if err != nil {
		return fmt.Errorf("read migration: %w", err)
	}

	ac, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return err
	}
	defer ac.Close()

	op, err := ac.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          fmt.Sprintf("projects/%s/instances/%s", project, inst),
		CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", db),
		ExtraStatements: splitDDL(string(ddl)),
	})
	if err != nil {
		return err
	}
	_, err = op.Wait(ctx)
	return err
}

// splitDDL splits a SQL file into individual DDL statements.
func splitDDL(sql string) []string {
	var stmts []string
	current := ""
	for _, line := range splitLines(sql) {
		current += line + "\n"
		if len(current) > 0 && current[len(current)-2] == ';' {
			stmts = append(stmts, current[:len(current)-2])
			current = ""
		}
	}
	return stmts
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i, c := range s {
		if c == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
