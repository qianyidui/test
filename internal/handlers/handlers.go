package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/example/farm/internal/dal"
	"github.com/example/farm/internal/dto"
	"github.com/go-chi/chi/v5"
)

type APIHandler struct {
	categoryDAL *dal.CategoryDAL
	productDAL  *dal.ProductDAL
	farmDAL     *dal.FarmDAL
}

func NewAPIHandler(categoryDAL *dal.CategoryDAL, productDAL *dal.ProductDAL, farmDAL *dal.FarmDAL) *APIHandler {
	return &APIHandler{
		categoryDAL: categoryDAL,
		productDAL:  productDAL,
		farmDAL:     farmDAL,
	}
}

func (h *APIHandler) RegisterRoutes(r chi.Router) {
	r.Get("/categories", h.GetCategories)
	r.Get("/products", h.GetProducts)
	r.Get("/products/{id}", h.GetProductByID)
	r.Get("/farm", h.GetFarm)
}

func (h *APIHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	includeCount := false
	if countParam := r.URL.Query().Get("includeCount"); countParam != "" {
		val, err := strconv.ParseBool(countParam)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid includeCount parameter")
			return
		}
		includeCount = val
	}

	categories, err := h.categoryDAL.GetAllCategories(includeCount)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to fetch categories")
		return
	}

	var response []dto.CategoryResponse
	for _, cat := range categories {
		response = append(response, dto.NewCategoryResponse(cat))
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *APIHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	categoryID := 0
	if catParam := r.URL.Query().Get("categoryId"); catParam != "" {
		val, err := strconv.Atoi(catParam)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid categoryId parameter")
			return
		}
		categoryID = val
	}

	page := 1
	if pageParam := r.URL.Query().Get("page"); pageParam != "" {
		val, err := strconv.Atoi(pageParam)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid page parameter")
			return
		}
		if val > 0 {
			page = val
		}
	}

	pageSize := 10
	if pageSizeParam := r.URL.Query().Get("pageSize"); pageSizeParam != "" {
		val, err := strconv.Atoi(pageSizeParam)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid pageSize parameter")
			return
		}
		if val > 0 && val <= 100 {
			pageSize = val
		}
	}

	products, total, err := h.productDAL.GetProducts(categoryID, page, pageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to fetch products")
		return
	}

	var productResponses []dto.ProductSummaryResponse
	for _, product := range products {
		productResponses = append(productResponses, dto.NewProductSummaryResponse(product))
	}

	response := map[string]interface{}{
		"products": productResponses,
		"page":     page,
		"pageSize": pageSize,
		"total":    total,
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *APIHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	product, category, err := h.productDAL.GetProductByID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to fetch product")
		return
	}

	if product == nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}

	response := dto.NewProductDetailResponse(*product, category.Name)
	respondJSON(w, http.StatusOK, response)
}

func (h *APIHandler) GetFarm(w http.ResponseWriter, r *http.Request) {
	farm, err := h.farmDAL.GetFarmInfo()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to fetch farm information")
		return
	}

	if farm == nil {
		respondError(w, http.StatusNotFound, "farm information not found")
		return
	}

	response := dto.NewFarmResponse(*farm)
	respondJSON(w, http.StatusOK, response)
}

func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, statusCode int, message string) {
	respondJSON(w, statusCode, map[string]string{"error": message})
}
