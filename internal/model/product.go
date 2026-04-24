package model

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	ProductTypeSayuran = "Sayuran"
	ProductTypeProtein = "Protein"
	ProductTypeBuah    = "Buah"
	ProductTypeSnack   = "Snack"
)

var allowedProductTypes = map[string]string{
	"sayuran": ProductTypeSayuran,
	"protein": ProductTypeProtein,
	"buah":    ProductTypeBuah,
	"snack":   ProductTypeSnack,
}

type Product struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Type      string    `json:"type" db:"type"`
	Price     float64   `json:"price" db:"price"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateProductRequest struct {
	Name  string  `json:"name"`
	Type  string  `json:"type"`
	Price float64 `json:"price"`
}

type ListProductsParams struct {
	Search string
	Type   string
	SortBy string
	Order  string
	Limit  int
	Cursor string
	Prev   string
	Offset int
}

type ProductListResult struct {
	Items      []Product `json:"items"`
	TotalCount int64     `json:"total_count"`
	NextCursor string    `json:"next_cursor,omitempty"`
	PrevCursor string    `json:"prev_cursor,omitempty"`
}

type ProductCursor struct {
	SortBy    string `json:"sort_by"`
	Order     string `json:"order"`
	SortValue string `json:"sort_value"`
	ID        string `json:"id"`
}

func (p CreateProductRequest) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if _, ok := allowedProductTypes[strings.ToLower(strings.TrimSpace(p.Type))]; !ok {
		return fmt.Errorf("type must be one of: Sayuran, Protein, Buah, Snack")
	}
	if p.Price <= 0 {
		return fmt.Errorf("price must be greater than 0")
	}
	return nil
}

func NormalizeProductType(v string) (string, bool) {
	t, ok := allowedProductTypes[strings.ToLower(strings.TrimSpace(v))]
	return t, ok
}

func (p ListProductsParams) Normalize() (ListProductsParams, error) {
	out := p
	out.Search = strings.TrimSpace(p.Search)
	out.Type = strings.TrimSpace(p.Type)
	out.Cursor = strings.TrimSpace(p.Cursor)
	out.Prev = strings.TrimSpace(p.Prev)

	if out.Cursor != "" && out.Prev != "" {
		return ListProductsParams{}, fmt.Errorf("cursor and prev_cursor cannot be used together")
	}

	if out.Type != "" {
		normType, ok := NormalizeProductType(out.Type)
		if !ok {
			return ListProductsParams{}, fmt.Errorf("type must be one of: Sayuran, Protein, Buah, Snack")
		}
		out.Type = normType
	}

	sortBy := strings.ToLower(strings.TrimSpace(out.SortBy))
	switch sortBy {
	case "", "date", "created_at":
		out.SortBy = "created_at"
	case "price":
		out.SortBy = "price"
	case "name", "product_name":
		out.SortBy = "name"
	default:
		return ListProductsParams{}, fmt.Errorf("sort must be one of: date, price, name")
	}

	order := strings.ToLower(strings.TrimSpace(out.Order))
	switch order {
	case "", "desc":
		out.Order = "desc"
	case "asc":
		out.Order = "asc"
	default:
		return ListProductsParams{}, fmt.Errorf("order must be asc or desc")
	}

	if out.Limit <= 0 {
		out.Limit = 20
	}
	if out.Limit > 100 {
		out.Limit = 100
	}
	if out.Offset < 0 {
		out.Offset = 0
	}

	return out, nil
}

func EncodeCursor(c ProductCursor) (string, error) {
	payload, err := json.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("marshal cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func DecodeCursor(raw string) (ProductCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(raw))
	if err != nil {
		return ProductCursor{}, fmt.Errorf("decode cursor: %w", err)
	}

	var c ProductCursor
	if err := json.Unmarshal(decoded, &c); err != nil {
		return ProductCursor{}, fmt.Errorf("unmarshal cursor: %w", err)
	}

	if strings.TrimSpace(c.SortBy) == "" || strings.TrimSpace(c.Order) == "" || strings.TrimSpace(c.SortValue) == "" || strings.TrimSpace(c.ID) == "" {
		return ProductCursor{}, fmt.Errorf("cursor is missing required fields")
	}

	return c, nil
}

func SortValueFromProduct(sortBy string, p Product) string {
	switch sortBy {
	case "price":
		return strconv.FormatFloat(p.Price, 'f', -1, 64)
	case "name":
		return strings.ToLower(p.Name)
	default:
		return p.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
}
