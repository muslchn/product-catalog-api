package http

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/muslchn/product-catalog-api/internal/model"
	"github.com/muslchn/product-catalog-api/internal/usecase"
	"github.com/muslchn/product-catalog-api/pkg/response"
)

type ProductHandler struct {
	usecase usecase.ProductUsecase
}

func NewProductHandler(usecase usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{usecase: usecase}
}

func (h *ProductHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Post("/", h.createProduct)
	r.Get("/", h.listProducts)
	r.Get("/{id}", h.getProductByID)
	return r
}

func (h *ProductHandler) createProduct(w http.ResponseWriter, r *http.Request) {
	var req model.CreateProductRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		response.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "invalid request body")
		return
	}

	product, err := h.usecase.Create(r.Context(), req)
	if err != nil {
		response.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error())
		return
	}

	response.JSON(w, http.StatusCreated, response.Envelope{
		"error":   false,
		"message": "product created",
		"data":    product,
	})
}

func (h *ProductHandler) listProducts(w http.ResponseWriter, r *http.Request) {
	limit := parseInt(r.URL.Query().Get("limit"), 20)
	offset := parseInt(r.URL.Query().Get("offset"), 0)
	cursor := strings.TrimSpace(r.URL.Query().Get("cursor"))
	prevCursor := strings.TrimSpace(r.URL.Query().Get("prev_cursor"))

	params := model.ListProductsParams{
		Search: strings.TrimSpace(r.URL.Query().Get("search")),
		Type:   strings.TrimSpace(r.URL.Query().Get("type")),
		SortBy: strings.TrimSpace(r.URL.Query().Get("sort")),
		Order:  strings.TrimSpace(r.URL.Query().Get("order")),
		Limit:  limit,
		Cursor: cursor,
		Prev:   prevCursor,
		Offset: offset,
	}

	result, err := h.usecase.List(r.Context(), params)
	if err != nil {
		response.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error())
		return
	}

	response.JSON(w, http.StatusOK, response.Envelope{
		"error": false,
		"data":  result.Items,
		"meta": response.Envelope{
			"limit":       limit,
			"total_count": result.TotalCount,
			"next_cursor": result.NextCursor,
			"prev_cursor": result.PrevCursor,
		},
	})
}

func (h *ProductHandler) getProductByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	product, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "invalid product id") {
			response.WriteProblem(w, r, http.StatusNotFound, "Not Found", fmt.Sprintf("product %s not found", id))
			return
		}
		response.WriteProblem(w, r, http.StatusInternalServerError, "Internal Server Error", "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, response.Envelope{
		"error": false,
		"data":  product,
	})
}

func parseInt(v string, fallback int) int {
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
