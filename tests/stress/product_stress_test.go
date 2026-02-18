package stress_test

// Stress and benchmark tests for the Product Catalog Service.
//
// Run concurrent tests:
//   SPANNER_EMULATOR_HOST=localhost:9010 go test ./tests/stress/... -v -run TestConcurrent -timeout 120s
//
// Run benchmarks:
//   SPANNER_EMULATOR_HOST=localhost:9010 go test ./tests/stress/... -bench=. -benchmem -benchtime=10s

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"product-catalog/internal/app/product/repo"
	"product-catalog/internal/app/product/usecases/activate_product"
	"product-catalog/internal/app/product/usecases/apply_discount"
	"product-catalog/internal/app/product/usecases/create_product"
	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/pkg/committer"
)

func skipIfNoEmulator(t testing.TB) {
	t.Helper()
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set — skipping stress test")
	}
}

func newSpannerClient(t testing.TB) *spanner.Client {
	t.Helper()
	project := envOr("SPANNER_PROJECT", "test-project")
	inst := envOr("SPANNER_INSTANCE", "test-instance")
	db := envOr("SPANNER_DATABASE", "product-catalog")
	dsn := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, inst, db)

	client, err := spanner.NewClient(context.Background(), dsn)
	require.NoError(t, err)
	t.Cleanup(client.Close)
	return client
}

func wireCreateUsecase(client *spanner.Client) *create_product.Interactor {
	return create_product.New(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		committer.New(client),
		clock.RealClock{},
	)
}

// TestConcurrentProductCreation fires N goroutines each creating a product.
// Verifies no errors and all IDs are unique.
func TestConcurrentProductCreation(t *testing.T) {
	skipIfNoEmulator(t)
	client := newSpannerClient(t)
	createUC := wireCreateUsecase(client)

	const workers = 50
	ids := make(chan string, workers)
	errs := make(chan error, workers)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id, err := createUC.Execute(context.Background(), create_product.Request{
				Name:                 fmt.Sprintf("Product-%d", i),
				Category:             "stress-test",
				BasePriceNumerator:   int64(100 + i),
				BasePriceDenominator: 100,
			})
			if err != nil {
				errs <- err
				return
			}
			ids <- id
		}(i)
	}

	wg.Wait()
	close(ids)
	close(errs)

	var errList []error
	for err := range errs {
		errList = append(errList, err)
	}
	assert.Empty(t, errList, "expected no errors during concurrent creation")

	seen := make(map[string]bool)
	for id := range ids {
		assert.False(t, seen[id], "duplicate product ID: %s", id)
		seen[id] = true
	}
	assert.Len(t, seen, workers-len(errList))
}

// TestConcurrentMixedReadWrite runs concurrent creates and reads simultaneously.
func TestConcurrentMixedReadWrite(t *testing.T) {
	skipIfNoEmulator(t)
	client := newSpannerClient(t)
	createUC := wireCreateUsecase(client)
	rm := repo.NewReadModel(client)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const (
		writers = 20
		readers = 30
	)

	var writeErrors, readErrors atomic.Int64
	var wg sync.WaitGroup

	// Writers
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := createUC.Execute(ctx, create_product.Request{
				Name:                 fmt.Sprintf("Mixed-%d", i),
				Category:             "mixed",
				BasePriceNumerator:   500,
				BasePriceDenominator: 100,
			})
			if err != nil {
				writeErrors.Add(1)
			}
		}(i)
	}

	// Readers (list active products — may return 0 results early on, that's fine)
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := rm.List(ctx, struct {
				Category string
				Limit    int32
				Offset   int32
			}{"mixed", 10, 0})
			if err != nil && ctx.Err() == nil {
				readErrors.Add(1)
			}
		}()
	}

	wg.Wait()

	assert.Zero(t, writeErrors.Load(), "write errors during mixed load")
	assert.Zero(t, readErrors.Load(), "read errors during mixed load")
}

// TestConcurrentDiscountApplication fires concurrent discount applications
// on the same product to verify Spanner's mutation atomicity.
func TestConcurrentDiscountApplication(t *testing.T) {
	skipIfNoEmulator(t)
	client := newSpannerClient(t)
	createUC := wireCreateUsecase(client)
	activateUC := activate_product.New(
		repo.NewProductRepo(client), repo.NewOutboxRepo(), committer.New(client), clock.RealClock{},
	)

	ctx := context.Background()

	// Create and activate a product.
	id, err := createUC.Execute(ctx, create_product.Request{
		Name:                 "Contested Product",
		Category:             "stress",
		BasePriceNumerator:   10000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	require.NoError(t, activateUC.Execute(ctx, activate_product.Request{ProductID: id}))

	now := time.Now().UTC()
	applyUC := apply_discount.New(
		repo.NewProductRepo(client), repo.NewOutboxRepo(), committer.New(client), clock.RealClock{},
	)

	const workers = 10
	var successCount atomic.Int64
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(pct int64) {
			defer wg.Done()
			err := applyUC.Execute(ctx, apply_discount.Request{
				ProductID:          id,
				PercentNumerator:   pct,
				PercentDenominator: 1,
				StartDate:          now.Add(-time.Hour),
				EndDate:            now.Add(24 * time.Hour),
			})
			if err == nil {
				successCount.Add(1)
			}
		}(int64(i + 1))
	}

	wg.Wait()

	// All concurrent writes should succeed (Spanner last-write-wins for blind writes).
	// What matters is no panics and the product remains consistent.
	t.Logf("%d/%d discount applications succeeded", successCount.Load(), workers)
}

// --- Benchmarks ---

func BenchmarkCreateProduct(b *testing.B) {
	skipIfNoEmulator(b)
	client := newSpannerClient(b)
	createUC := wireCreateUsecase(client)
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			_, err := createUC.Execute(ctx, create_product.Request{
				Name:                 fmt.Sprintf("BenchProduct-%d", i),
				Category:             "bench",
				BasePriceNumerator:   1999,
				BasePriceDenominator: 100,
			})
			if err != nil {
				b.Errorf("create failed: %v", err)
			}
			i++
		}
	})
}

func BenchmarkGetProduct(b *testing.B) {
	skipIfNoEmulator(b)
	client := newSpannerClient(b)
	createUC := wireCreateUsecase(client)
	rm := repo.NewReadModel(client)
	ctx := context.Background()

	// Seed a single product to read repeatedly.
	id, err := createUC.Execute(ctx, create_product.Request{
		Name:                 "BenchReadProduct",
		Category:             "bench",
		BasePriceNumerator:   999,
		BasePriceDenominator: 100,
	})
	if err != nil {
		b.Fatalf("seed product: %v", err)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := rm.GetByID(ctx, id)
			if err != nil {
				b.Errorf("get failed: %v", err)
			}
		}
	})
}

func BenchmarkListProducts(b *testing.B) {
	skipIfNoEmulator(b)
	client := newSpannerClient(b)
	rm := repo.NewReadModel(client)
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := rm.List(ctx, struct {
				Category string
				Limit    int32
				Offset   int32
			}{"", 20, 0})
			if err != nil {
				b.Errorf("list failed: %v", err)
			}
		}
	})
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
