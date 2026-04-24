package repository

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/muslchn/product-catalog-api/internal/model"
)

type ProductRepository interface {
	Create(ctx context.Context, p *model.Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Product, error)
	List(ctx context.Context, params model.ListProductsParams) (model.ProductListResult, error)
}

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(ctx context.Context, p *model.Product) error {
	q := `
		INSERT INTO products (id, name, type, price, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, q, p.ID, p.Name, p.Type, p.Price, p.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	return nil
}

func (r *productRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Product, error) {
	q := `
		SELECT id, name, type, price, created_at
		FROM products
		WHERE id = $1
	`
	var p model.Product
	if err := r.db.QueryRowContext(ctx, q, id).Scan(&p.ID, &p.Name, &p.Type, &p.Price, &p.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, fmt.Errorf("query product by id: %w", err)
	}
	return &p, nil
}

func (r *productRepository) List(ctx context.Context, params model.ListProductsParams) (model.ProductListResult, error) {
	q := strings.Builder{}
	q.WriteString(`
		SELECT id, name, type, price, created_at
		FROM products
	`)

	var (
		args       []any
		conditions []string
	)

	if params.Search != "" {
		if id, err := uuid.Parse(params.Search); err == nil {
			args = append(args, id)
			argIdx := len(args)
			args = append(args, "%"+params.Search+"%")
			conditions = append(conditions, fmt.Sprintf("(id = $%d OR name ILIKE $%d)", argIdx, len(args)))
		} else {
			args = append(args, "%"+params.Search+"%")
			conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", len(args)))
		}
	}

	if params.Type != "" {
		args = append(args, params.Type)
		conditions = append(conditions, fmt.Sprintf("LOWER(type) = LOWER($%d)", len(args)))
	}

	if len(conditions) > 0 {
		q.WriteString(" WHERE ")
		q.WriteString(strings.Join(conditions, " AND "))
	}

	countQuery := strings.Builder{}
	countQuery.WriteString("SELECT COUNT(1) FROM products")
	if len(conditions) > 0 {
		countQuery.WriteString(" WHERE ")
		countQuery.WriteString(strings.Join(conditions, " AND "))
	}

	var totalCount int64
	if err := r.db.QueryRowContext(ctx, countQuery.String(), args...).Scan(&totalCount); err != nil {
		return model.ProductListResult{}, fmt.Errorf("count products: %w", err)
	}

	cursorRaw := params.Cursor
	isPreviousPage := false
	if params.Prev != "" {
		cursorRaw = params.Prev
		isPreviousPage = true
	}

	if cursorRaw != "" {
		cursor, err := model.DecodeCursor(cursorRaw)
		if err != nil {
			return model.ProductListResult{}, fmt.Errorf("invalid cursor")
		}
		if cursor.SortBy != params.SortBy || cursor.Order != params.Order {
			return model.ProductListResult{}, fmt.Errorf("cursor does not match current sort/order")
		}

		op := ">"
		if params.Order == "desc" {
			op = "<"
		}
		if isPreviousPage {
			op = inverseComparison(op)
		}

		var sortArg any
		switch params.SortBy {
		case "price":
			price, parseErr := strconv.ParseFloat(cursor.SortValue, 64)
			if parseErr != nil {
				return model.ProductListResult{}, fmt.Errorf("invalid cursor")
			}
			sortArg = price
		case "name":
			sortArg = strings.ToLower(cursor.SortValue)
		default:
			ts, parseErr := time.Parse(time.RFC3339Nano, cursor.SortValue)
			if parseErr != nil {
				return model.ProductListResult{}, fmt.Errorf("invalid cursor")
			}
			sortArg = ts
		}

		cursorID, err := uuid.Parse(cursor.ID)
		if err != nil {
			return model.ProductListResult{}, fmt.Errorf("invalid cursor")
		}

		args = append(args, sortArg)
		sortArgIdx := len(args)
		args = append(args, cursorID)
		idArgIdx := len(args)

		sortExpr := params.SortBy
		if params.SortBy == "name" {
			sortExpr = "LOWER(name)"
		}

		cursorCondition := fmt.Sprintf("(%s %s $%d OR (%s = $%d AND id %s $%d))", sortExpr, op, sortArgIdx, sortExpr, sortArgIdx, op, idArgIdx)
		if len(conditions) == 0 {
			q.WriteString(" WHERE ")
		} else {
			q.WriteString(" AND ")
		}
		q.WriteString(cursorCondition)
	}

	queryOrder := params.Order
	if isPreviousPage {
		queryOrder = inverseOrder(params.Order)
	}

	if params.SortBy == "name" {
		q.WriteString(fmt.Sprintf(" ORDER BY LOWER(name) %s, id %s", queryOrder, queryOrder))
	} else {
		q.WriteString(fmt.Sprintf(" ORDER BY %s %s, id %s", params.SortBy, queryOrder, queryOrder))
	}

	args = append(args, params.Limit+1)
	limitIdx := len(args)
	q.WriteString(fmt.Sprintf(" LIMIT $%d", limitIdx))

	rows, err := r.db.QueryContext(ctx, q.String(), args...)
	if err != nil {
		return model.ProductListResult{}, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Price, &p.CreatedAt); err != nil {
			return model.ProductListResult{}, fmt.Errorf("scan listed product: %w", err)
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return model.ProductListResult{}, fmt.Errorf("iterate listed products: %w", err)
	}

	result := model.ProductListResult{
		Items:      products,
		TotalCount: totalCount,
	}

	hasMoreInQueryDirection := len(products) > params.Limit
	if hasMoreInQueryDirection {
		result.Items = products[:params.Limit]
	}

	if isPreviousPage {
		slices.Reverse(result.Items)
	}

	if len(result.Items) > 0 {
		first := result.Items[0]
		last := result.Items[len(result.Items)-1]

		if isPreviousPage {
			next, err := model.EncodeCursor(model.ProductCursor{
				SortBy:    params.SortBy,
				Order:     params.Order,
				SortValue: model.SortValueFromProduct(params.SortBy, last),
				ID:        last.ID.String(),
			})
			if err != nil {
				return model.ProductListResult{}, fmt.Errorf("encode next cursor: %w", err)
			}
			result.NextCursor = next

			if hasMoreInQueryDirection {
				prev, err := model.EncodeCursor(model.ProductCursor{
					SortBy:    params.SortBy,
					Order:     params.Order,
					SortValue: model.SortValueFromProduct(params.SortBy, first),
					ID:        first.ID.String(),
				})
				if err != nil {
					return model.ProductListResult{}, fmt.Errorf("encode previous cursor: %w", err)
				}
				result.PrevCursor = prev
			}
		} else {
			if hasMoreInQueryDirection {
				next, err := model.EncodeCursor(model.ProductCursor{
					SortBy:    params.SortBy,
					Order:     params.Order,
					SortValue: model.SortValueFromProduct(params.SortBy, last),
					ID:        last.ID.String(),
				})
				if err != nil {
					return model.ProductListResult{}, fmt.Errorf("encode next cursor: %w", err)
				}
				result.NextCursor = next
			}

			if cursorRaw != "" {
				prev, err := model.EncodeCursor(model.ProductCursor{
					SortBy:    params.SortBy,
					Order:     params.Order,
					SortValue: model.SortValueFromProduct(params.SortBy, first),
					ID:        first.ID.String(),
				})
				if err != nil {
					return model.ProductListResult{}, fmt.Errorf("encode previous cursor: %w", err)
				}
				result.PrevCursor = prev
			}
		}
	}

	return result, nil
}

func inverseOrder(order string) string {
	if strings.EqualFold(order, "asc") {
		return "desc"
	}
	return "asc"
}

func inverseComparison(op string) string {
	if op == ">" {
		return "<"
	}
	return ">"
}
