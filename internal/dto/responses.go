package dto

import "github.com/example/farm/internal/models"

type CategoryResponse struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	ProductCount int    `json:"productCount"`
}

type ProductSummaryResponse struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	CategoryID  int     `json:"categoryId"`
	ImageURL    string  `json:"imageUrl"`
}

type ProductDetailResponse struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	CategoryID  int     `json:"categoryId"`
	Stock       int     `json:"stock"`
	ImageURL    string  `json:"imageUrl"`
	Category    string  `json:"category"`
}

type FarmResponse struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Location    string `json:"location"`
	Established int    `json:"established"`
	OwnerName   string `json:"ownerName"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
}

func NewCategoryResponse(category models.Category) CategoryResponse {
	return CategoryResponse{
		ID:           category.ID,
		Name:         category.Name,
		Description:  category.Description,
		ProductCount: category.ProductCount,
	}
}

func NewProductSummaryResponse(product models.Product) ProductSummaryResponse {
	return ProductSummaryResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		CategoryID:  product.CategoryID,
		ImageURL:    product.ImageURL,
	}
}

func NewProductDetailResponse(product models.Product, categoryName string) ProductDetailResponse {
	return ProductDetailResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		CategoryID:  product.CategoryID,
		Stock:       product.Stock,
		ImageURL:    product.ImageURL,
		Category:    categoryName,
	}
}

func NewFarmResponse(farm models.Farm) FarmResponse {
	return FarmResponse{
		Name:        farm.Name,
		Description: farm.Description,
		Location:    farm.Location,
		Established: farm.Established,
		OwnerName:   farm.OwnerName,
		Email:       farm.Email,
		Phone:       farm.Phone,
	}
}
