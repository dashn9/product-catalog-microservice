package stress_test

// Stress and benchmark tests for the Product Catalog Service.
//
// Run concurrent tests:
//
//	SPANNER_EMULATOR_HOST=localhost:9010 go test ./tests/stress/... -v -run TestConcurrent -timeout 120s
//
// Run benchmarks:
//
//	SPANNER_EMULATOR_HOST=localhost:9010 go test ./tests/stress/... -bench=. -benchmem -benchtime=10s
//
// Run with CPU profile:
//
//	SPANNER_EMULATOR_HOST=localhost:9010 go test ./tests/stress/... -bench=. -benchmem -cpuprofile=cpu.prof -memprofile=mem.prof
//	go tool pprof cpu.prof
//	go tool pprof mem.prof

import (
	"context"
	"fmt"
	"os"
	"runtime/pprof"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"product-catalog/internal/app/product/contracts"
	"product-catalog/internal/app/product/repo"
	"product-catalog/internal/app/product/usecases/activate_product"
	"product-catalog/internal/app/product/usecases/apply_discount"
	"product-catalog/internal/app/product/usecases/create_product"
	"product-catalog/internal/app/product/usecases/deactivate_product"
	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/pkg/committer"
)

var cpuProfileFile *os.File

func TestMain(m *testing.M) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		os.Exit(m.Run())
	}

	// Start CPU profile if -cpuprofile flag is not already handled by testing package.
	// This covers the case where tests are run without -cpuprofile but you still want
	// a profile written to a known location.
	if os.Getenv("STRESS_CPU_PROFILE") != "" {
		f, err := os.Create(os.Getenv("STRESS_CPU_PROFILE"))
		if err == nil {
			cpuProfileFile = f
			pprof.StartCPUProfile(f)
		}
	}

	code := m.Run()

	if cpuProfileFile != nil {
		pprof.StopCPUProfile()
		cpuProfileFile.Close()
	}

	if os.Getenv("STRESS_MEM_PROFILE") != "" {
		f, err := os.Create(os.Getenv("STRESS_MEM_PROFILE"))
		if err == nil {
			pprof.WriteHeapProfile(f)
			f.Close()
		}
	}

	os.Exit(code)
}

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

func wireActivateUsecase(client *spanner.Client) *activate_product.Interactor {
	return activate_product.New(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		committer.New(client),
		clock.RealClock{},
	)
}

func wireDeactivateUsecase(client *spanner.Client) *deactivate_product.Interactor {
	return deactivate_product.New(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		committer.New(client),
		clock.RealClock{},
	)
}

func wireApplyDiscountUsecase(client *spanner.Client) *apply_discount.Interactor {
	return apply_discount.New(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		committer.New(client),
		clock.RealClock{},
	)
}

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
				Name:      fmt.Sprintf("Product-%d", i),
				Category:  "stress-test",
				BasePrice: fmt.Sprintf("%.2f", float64(100+i)/100.0),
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

	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := createUC.Execute(ctx, create_product.Request{
				Name:      fmt.Sprintf("Mixed-%d", i),
				Category:  "mixed",
				BasePrice: "5.00",
			})
			if err != nil {
				writeErrors.Add(1)
			}
		}(i)
	}

	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := rm.List(ctx, contracts.ListFilter{Category: "mixed", Limit: 10})
			if err != nil && ctx.Err() == nil {
				readErrors.Add(1)
			}
		}()
	}

	wg.Wait()

	assert.Zero(t, writeErrors.Load(), "write errors during mixed load")
	assert.Zero(t, readErrors.Load(), "read errors during mixed load")
}

func TestConcurrentDiscountApplication(t *testing.T) {
	skipIfNoEmulator(t)
	client := newSpannerClient(t)
	createUC := wireCreateUsecase(client)
	activateUC := wireActivateUsecase(client)

	ctx := context.Background()

	id, err := createUC.Execute(ctx, create_product.Request{
		Name:      "Contested Product",
		Category:  "stress",
		BasePrice: "100.00",
	})
	require.NoError(t, err)
	require.NoError(t, activateUC.Execute(ctx, activate_product.Request{ProductID: id}))

	now := time.Now().UTC()
	applyUC := wireApplyDiscountUsecase(client)

	const workers = 10
	var successCount atomic.Int64
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(pct int) {
			defer wg.Done()
			err := applyUC.Execute(ctx, apply_discount.Request{
				ProductID:       id,
				DiscountPercent: fmt.Sprintf("%d", pct),
				StartDate:       now.Add(-time.Hour),
				EndDate:         now.Add(24 * time.Hour),
			})
			if err == nil {
				successCount.Add(1)
			}
		}(i + 1)
	}

	wg.Wait()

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
				Name:      fmt.Sprintf("BenchProduct-%d", i),
				Category:  "bench",
				BasePrice: "19.99",
			})
			if err != nil {
				b.Errorf("create failed: %v", err)
			}
			i++
		}
	})
}

func BenchmarkActivateProduct(b *testing.B) {
	skipIfNoEmulator(b)
	client := newSpannerClient(b)
	createUC := wireCreateUsecase(client)
	activateUC := wireActivateUsecase(client)
	ctx := context.Background()

	// Pre-create products to activate.
	ids := make([]string, b.N)
	for i := range ids {
		id, err := createUC.Execute(ctx, create_product.Request{
			Name:      fmt.Sprintf("ActivateBench-%d", i),
			Category:  "bench-activate",
			BasePrice: "9.99",
		})
		if err != nil {
			b.Fatalf("seed product: %v", err)
		}
		ids[i] = id
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := activateUC.Execute(ctx, activate_product.Request{ProductID: ids[i]}); err != nil {
			b.Errorf("activate failed: %v", err)
		}
	}
}

func BenchmarkApplyDiscount(b *testing.B) {
	skipIfNoEmulator(b)
	client := newSpannerClient(b)
	createUC := wireCreateUsecase(client)
	activateUC := wireActivateUsecase(client)
	deactivateUC := wireDeactivateUsecase(client)
	applyUC := wireApplyDiscountUsecase(client)
	ctx := context.Background()

	// Pre-create and activate a single product; reactivate between iterations.
	id, err := createUC.Execute(ctx, create_product.Request{
		Name:      "DiscountBench",
		Category:  "bench-discount",
		BasePrice: "100.00",
	})
	if err != nil {
		b.Fatalf("seed product: %v", err)
	}
	if err := activateUC.Execute(ctx, activate_product.Request{ProductID: id}); err != nil {
		b.Fatalf("activate product: %v", err)
	}

	now := time.Now().UTC()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := applyUC.Execute(ctx, apply_discount.Request{
			ProductID:       id,
			DiscountPercent: "10",
			StartDate:       now.Add(-time.Hour),
			EndDate:         now.Add(24 * time.Hour),
		})
		if err != nil {
			b.Errorf("apply discount failed: %v", err)
		}
		// Deactivate + reactivate so product accepts discount next round.
		_ = deactivateUC.Execute(ctx, deactivate_product.Request{ProductID: id})
		_ = activateUC.Execute(ctx, activate_product.Request{ProductID: id})
	}
}

func BenchmarkGetProduct(b *testing.B) {
	skipIfNoEmulator(b)
	client := newSpannerClient(b)
	createUC := wireCreateUsecase(client)
	rm := repo.NewReadModel(client)
	ctx := context.Background()

	id, err := createUC.Execute(ctx, create_product.Request{
		Name:      "BenchReadProduct",
		Category:  "bench",
		BasePrice: "9.99",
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
			_, err := rm.List(ctx, contracts.ListFilter{Limit: 20})
			if err != nil {
				b.Errorf("list failed: %v", err)
			}
		}
	})
}

func BenchmarkListProductsWithCategoryFilter(b *testing.B) {
	skipIfNoEmulator(b)
	client := newSpannerClient(b)
	createUC := wireCreateUsecase(client)
	rm := repo.NewReadModel(client)
	ctx := context.Background()

	// Seed a few products in a known category.
	for i := 0; i < 10; i++ {
		_, _ = createUC.Execute(ctx, create_product.Request{
			Name:      fmt.Sprintf("BenchCat-%d", i),
			Category:  "bench-category",
			BasePrice: "5.00",
		})
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := rm.List(ctx, contracts.ListFilter{Category: "bench-category", Limit: 20})
			if err != nil {
				b.Errorf("list with filter failed: %v", err)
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
