package usecase

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/muslchn/product-catalog-api/internal/cache"
	"github.com/muslchn/product-catalog-api/internal/model"
	"github.com/muslchn/product-catalog-api/internal/repository"
)

type ProductCache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	DeleteByPrefix(ctx context.Context, prefix string) error
}

type ProductUsecase interface {
	Create(ctx context.Context, req model.CreateProductRequest) (*model.Product, error)
	GetByID(ctx context.Context, id string) (*model.Product, error)
	List(ctx context.Context, params model.ListProductsParams) (model.ProductListResult, error)
}

type productService struct {
	repo     repository.ProductRepository
	cache    ProductCache
	cacheTTL time.Duration
	logger   *slog.Logger
}

func NewProductUsecase(repo repository.ProductRepository, cache ProductCache, cacheTTL time.Duration, logger *slog.Logger) ProductUsecase {
	return &productService{repo: repo, cache: cache, cacheTTL: cacheTTL, logger: logger}
}

func (s *productService) Create(ctx context.Context, req model.CreateProductRequest) (*model.Product, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	normType, _ := model.NormalizeProductType(req.Type)

	p := &model.Product{
		ID:        uuid.New(),
		Name:      strings.TrimSpace(req.Name),
		Type:      normType,
		Price:     req.Price,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}

	if err := s.cache.DeleteByPrefix(ctx, "products:list:"); err != nil {
		s.logger.Warn("failed to invalidate product list cache", "error", err)
	}

	return p, nil
}

func (s *productService) GetByID(ctx context.Context, id string) (*model.Product, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid product id")
	}

	p, err := s.repo.GetByID(ctx, parsedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return p, nil
}

func (s *productService) List(ctx context.Context, params model.ListProductsParams) (model.ProductListResult, error) {
	normParams, err := params.Normalize()
	if err != nil {
		return model.ProductListResult{}, err
	}

	cacheKey := listCacheKey(normParams)
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
		var result model.ProductListResult
		if unmarshalErr := json.Unmarshal([]byte(cached), &result); unmarshalErr == nil {
			return result, nil
		} else {
			s.logger.Warn("failed to decode cached products", "error", unmarshalErr)
		}
	} else if !cache.IsCacheMiss(err) {
		s.logger.Warn("failed to read products cache", "error", err)
	}

	result, err := s.repo.List(ctx, normParams)
	if err != nil {
		return model.ProductListResult{}, err
	}

	payload, err := json.Marshal(result)
	if err != nil {
		s.logger.Warn("failed to encode products for cache", "error", err)
		return result, nil
	}

	if err := s.cache.Set(ctx, cacheKey, string(payload), s.cacheTTL); err != nil {
		s.logger.Warn("failed to set products cache", "error", err)
	}

	return result, nil
}

func listCacheKey(params model.ListProductsParams) string {
	return fmt.Sprintf(
		"products:list:search=%s:type=%s:sort=%s:order=%s:limit=%d:cursor=%s:prev=%s",
		strings.ToLower(params.Search),
		strings.ToLower(params.Type),
		params.SortBy,
		params.Order,
		params.Limit,
		params.Cursor,
		params.Prev,
	)
}
