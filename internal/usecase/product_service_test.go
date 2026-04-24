package usecase

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/muslchn/product-catalog-api/internal/model"
)

type mockRepo struct {
	createFn  func(ctx context.Context, p *model.Product) error
	getByIDFn func(ctx context.Context, id uuid.UUID) (*model.Product, error)
	listFn    func(ctx context.Context, params model.ListProductsParams) (model.ProductListResult, error)
}

func (m mockRepo) Create(ctx context.Context, p *model.Product) error {
	if m.createFn != nil {
		return m.createFn(ctx, p)
	}
	return nil
}

func (m mockRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Product, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, sql.ErrNoRows
}

func (m mockRepo) List(ctx context.Context, params model.ListProductsParams) (model.ProductListResult, error) {
	if m.listFn != nil {
		return m.listFn(ctx, params)
	}
	return model.ProductListResult{}, nil
}

type mockCache struct {
	getFn            func(ctx context.Context, key string) (string, error)
	setFn            func(ctx context.Context, key, value string, ttl time.Duration) error
	deleteByPrefixFn func(ctx context.Context, prefix string) error
}

func (m mockCache) Get(ctx context.Context, key string) (string, error) {
	if m.getFn != nil {
		return m.getFn(ctx, key)
	}
	return "", errors.New("cache miss")
}

func (m mockCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if m.setFn != nil {
		return m.setFn(ctx, key, value, ttl)
	}
	return nil
}

func (m mockCache) DeleteByPrefix(ctx context.Context, prefix string) error {
	if m.deleteByPrefixFn != nil {
		return m.deleteByPrefixFn(ctx, prefix)
	}
	return nil
}

func TestCreateInvalidatesCache(t *testing.T) {
	invalidated := false
	service := NewProductUsecase(
		mockRepo{},
		mockCache{
			deleteByPrefixFn: func(ctx context.Context, prefix string) error {
				if prefix == "products:list:" {
					invalidated = true
				}
				return nil
			},
		},
		30*time.Second,
		slog.Default(),
	)

	_, err := service.Create(context.Background(), model.CreateProductRequest{
		Name:  "Apple",
		Type:  "Buah",
		Price: 10000,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	if !invalidated {
		t.Fatal("expected cache invalidation on product creation")
	}
}

func TestListUsesCacheWhenAvailable(t *testing.T) {
	service := NewProductUsecase(
		mockRepo{listFn: func(ctx context.Context, params model.ListProductsParams) (model.ProductListResult, error) {
			t.Fatal("repository should not be called on cache hit")
			return model.ProductListResult{}, nil
		}},
		mockCache{getFn: func(ctx context.Context, key string) (string, error) {
			return `{"items":[{"id":"3f2adca7-b9f1-493f-a318-ecf6348ec301","name":"Apple","type":"Buah","price":10000,"created_at":"2026-01-01T00:00:00Z"}],"total_count":1}`, nil
		}},
		30*time.Second,
		slog.Default(),
	)

	result, err := service.List(context.Background(), model.ListProductsParams{})
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}

	if len(result.Items) != 1 || result.Items[0].Name != "Apple" {
		t.Fatalf("unexpected products from cache: %+v", result)
	}
}

func TestGetByIDValidation(t *testing.T) {
	service := NewProductUsecase(mockRepo{}, mockCache{}, 30*time.Second, slog.Default())
	_, err := service.GetByID(context.Background(), "not-a-uuid")
	if err == nil {
		t.Fatal("expected error for invalid uuid")
	}
}
