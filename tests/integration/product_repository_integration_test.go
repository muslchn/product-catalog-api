//go:build integration
// +build integration

package integration_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/muslchn/product-catalog-api/internal/model"
	"github.com/muslchn/product-catalog-api/internal/repository"
)

func TestProductRepository_ListWithCursorAndTotalCount(t *testing.T) {
	ctx, db, cleanup := setupPostgres(t)
	defer cleanup()

	repo := repository.NewProductRepository(db)

	products := []model.Product{
		{ID: uuid.New(), Name: "Product C", Type: model.ProductTypeSnack, Price: 30000, CreatedAt: time.Now().UTC().Add(-1 * time.Hour)},
		{ID: uuid.New(), Name: "Product B", Type: model.ProductTypeBuah, Price: 20000, CreatedAt: time.Now().UTC().Add(-2 * time.Hour)},
		{ID: uuid.New(), Name: "Product A", Type: model.ProductTypeProtein, Price: 10000, CreatedAt: time.Now().UTC().Add(-3 * time.Hour)},
	}

	for _, p := range products {
		p := p
		if err := repo.Create(ctx, &p); err != nil {
			t.Fatalf("create product: %v", err)
		}
	}

	firstPage, err := repo.List(ctx, model.ListProductsParams{
		SortBy: "created_at",
		Order:  "desc",
		Limit:  2,
	})
	if err != nil {
		t.Fatalf("list first page: %v", err)
	}

	if firstPage.TotalCount != 3 {
		t.Fatalf("expected total count 3, got %d", firstPage.TotalCount)
	}
	if len(firstPage.Items) != 2 {
		t.Fatalf("expected first page size 2, got %d", len(firstPage.Items))
	}
	if firstPage.NextCursor == "" {
		t.Fatal("expected next cursor for first page")
	}

	secondPage, err := repo.List(ctx, model.ListProductsParams{
		SortBy: "created_at",
		Order:  "desc",
		Limit:  2,
		Cursor: firstPage.NextCursor,
	})
	if err != nil {
		t.Fatalf("list second page: %v", err)
	}

	if secondPage.TotalCount != 3 {
		t.Fatalf("expected total count 3 on second page, got %d", secondPage.TotalCount)
	}
	if len(secondPage.Items) != 1 {
		t.Fatalf("expected second page size 1, got %d", len(secondPage.Items))
	}
	if secondPage.PrevCursor == "" {
		t.Fatal("expected previous cursor on second page")
	}

	previousPage, err := repo.List(ctx, model.ListProductsParams{
		SortBy: "created_at",
		Order:  "desc",
		Limit:  2,
		Prev:   secondPage.PrevCursor,
	})
	if err != nil {
		t.Fatalf("list previous page: %v", err)
	}
	if len(previousPage.Items) != 2 {
		t.Fatalf("expected previous page size 2, got %d", len(previousPage.Items))
	}
}
