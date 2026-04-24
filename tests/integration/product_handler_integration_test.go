//go:build integration
// +build integration

package integration_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	httpHandler "github.com/muslchn/product-catalog-api/internal/handler/http"
	"github.com/muslchn/product-catalog-api/internal/model"
	"github.com/muslchn/product-catalog-api/internal/repository"
	"github.com/muslchn/product-catalog-api/internal/usecase"
)

type noopCache struct{}

func (noopCache) Get(ctx context.Context, key string) (string, error)                 { return "", redis.Nil }
func (noopCache) Set(ctx context.Context, key, value string, ttl time.Duration) error { return nil }
func (noopCache) DeleteByPrefix(ctx context.Context, prefix string) error             { return nil }

func TestProductHandler_ListIncludesMetadataAndCursor(t *testing.T) {
	ctx, db, cleanup := setupPostgres(t)
	defer cleanup()

	repo := repository.NewProductRepository(db)
	svc := usecase.NewProductUsecase(repo, noopCache{}, time.Second, slog.Default())
	h := httpHandler.NewProductHandler(svc)

	r := chi.NewRouter()
	r.Mount("/product", h.Routes())
	ts := httptest.NewServer(r)
	defer ts.Close()

	seed := []model.Product{
		{ID: uuid.New(), Name: "Newest", Type: model.ProductTypeBuah, Price: 12000, CreatedAt: time.Now().UTC().Add(-1 * time.Minute)},
		{ID: uuid.New(), Name: "Older", Type: model.ProductTypeSnack, Price: 9000, CreatedAt: time.Now().UTC().Add(-2 * time.Minute)},
	}
	for _, p := range seed {
		p := p
		if err := repo.Create(ctx, &p); err != nil {
			t.Fatalf("seed product: %v", err)
		}
	}

	resp, err := http.Get(ts.URL + "/product?limit=1&sort=date&order=desc")
	if err != nil {
		t.Fatalf("request first page: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 status, got %d", resp.StatusCode)
	}

	var first struct {
		Error bool            `json:"error"`
		Data  []model.Product `json:"data"`
		Meta  struct {
			Limit      int    `json:"limit"`
			TotalCount int64  `json:"total_count"`
			NextCursor string `json:"next_cursor"`
			PrevCursor string `json:"prev_cursor"`
		} `json:"meta"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&first); err != nil {
		t.Fatalf("decode first page response: %v", err)
	}

	if len(first.Data) != 1 {
		t.Fatalf("expected first page data size 1, got %d", len(first.Data))
	}
	if first.Meta.TotalCount != 2 {
		t.Fatalf("expected total_count 2, got %d", first.Meta.TotalCount)
	}
	if first.Meta.NextCursor == "" {
		t.Fatal("expected next_cursor in first page")
	}
	if first.Meta.PrevCursor != "" {
		t.Fatal("expected empty prev_cursor in first page")
	}

	resp2, err := http.Get(ts.URL + "/product?limit=1&sort=date&order=desc&cursor=" + first.Meta.NextCursor)
	if err != nil {
		t.Fatalf("request second page: %v", err)
	}
	defer resp2.Body.Close()

	var second struct {
		Data []model.Product `json:"data"`
		Meta struct {
			TotalCount int64  `json:"total_count"`
			NextCursor string `json:"next_cursor"`
			PrevCursor string `json:"prev_cursor"`
		} `json:"meta"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&second); err != nil {
		t.Fatalf("decode second page response: %v", err)
	}

	if len(second.Data) != 1 {
		t.Fatalf("expected second page data size 1, got %d", len(second.Data))
	}
	if second.Meta.TotalCount != 2 {
		t.Fatalf("expected total_count 2 on second page, got %d", second.Meta.TotalCount)
	}
	if second.Meta.PrevCursor == "" {
		t.Fatal("expected prev_cursor on second page")
	}

	resp3, err := http.Get(ts.URL + "/product?limit=1&sort=date&order=desc&prev_cursor=" + second.Meta.PrevCursor)
	if err != nil {
		t.Fatalf("request previous page: %v", err)
	}
	defer resp3.Body.Close()

	var previous struct {
		Data []model.Product `json:"data"`
	}
	if err := json.NewDecoder(resp3.Body).Decode(&previous); err != nil {
		t.Fatalf("decode previous page response: %v", err)
	}
	if len(previous.Data) != 1 {
		t.Fatalf("expected previous page size 1, got %d", len(previous.Data))
	}
	if previous.Data[0].Name != "Newest" {
		t.Fatalf("expected previous page to return Newest, got %s", previous.Data[0].Name)
	}
}

func TestProductHandler_ListInvalidCursorReturnsProblemDetails(t *testing.T) {
	ctx, db, cleanup := setupPostgres(t)
	defer cleanup()

	repo := repository.NewProductRepository(db)
	svc := usecase.NewProductUsecase(repo, noopCache{}, time.Second, slog.Default())
	h := httpHandler.NewProductHandler(svc)

	r := chi.NewRouter()
	r.Mount("/product", h.Routes())
	ts := httptest.NewServer(r)
	defer ts.Close()

	p := model.Product{ID: uuid.New(), Name: "One", Type: model.ProductTypeBuah, Price: 1000, CreatedAt: time.Now().UTC()}
	if err := repo.Create(ctx, &p); err != nil {
		t.Fatalf("seed product: %v", err)
	}

	resp, err := http.Get(ts.URL + "/product?cursor=invalid-cursor")
	if err != nil {
		t.Fatalf("request invalid cursor: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 status, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/problem+json") {
		t.Fatalf("expected problem+json content-type, got %s", ct)
	}

	var problem struct {
		Type   string `json:"type"`
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&problem); err != nil {
		t.Fatalf("decode problem response: %v", err)
	}
	if problem.Status != http.StatusBadRequest {
		t.Fatalf("expected problem status 400, got %d", problem.Status)
	}
}
