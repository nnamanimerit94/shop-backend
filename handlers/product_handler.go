package handlers

import (
	"net/http"
	"strconv"

	"shopbackend/config"
	"shopbackend/models"

	"github.com/gin-gonic/gin"
)

// ListProducts is public — anyone browsing the site sees the catalog
// with price per unit and quantity in stock, without needing to log in.
func ListProducts(c *gin.Context) {
	var products []models.Product
	if err := config.DB.Where("is_active = ?", true).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch products"})
		return
	}
	c.JSON(http.StatusOK, products)
}

type CreateProductInput struct {
	Name            string  `json:"name" binding:"required"`
	PricePerUnit    float64 `json:"price_per_unit" binding:"required,gt=0"`
	QuantityInStock int     `json:"quantity_in_stock" binding:"gte=0"`
}

// CreateProduct is owner-only (see routes.go — wrapped in OwnerOnly middleware).
func CreateProduct(c *gin.Context) {
	var input CreateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product := models.Product{
		Name:            input.Name,
		PricePerUnit:    input.PricePerUnit,
		QuantityInStock: input.QuantityInStock,
		IsActive:        true,
	}

	if err := config.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create product"})
		return
	}
	c.JSON(http.StatusCreated, product)
}

type UpdateStockInput struct {
	QuantityInStock *int  `json:"quantity_in_stock"`
	IsActive        *bool `json:"is_active"`
}

// UpdateStock lets you restock an item or mark it out-of-stock/hidden.
// Owner-only.
func UpdateStock(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	var input UpdateStockInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.QuantityInStock != nil {
		product.QuantityInStock = *input.QuantityInStock
	}
	if input.IsActive != nil {
		product.IsActive = *input.IsActive
	}

	if err := config.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update product"})
		return
	}
	c.JSON(http.StatusOK, product)
}
