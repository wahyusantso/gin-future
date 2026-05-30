package handlers

import (
	"gin-future/config"
	"gin-future/logger"
	"gin-future/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProductHandler struct{}

// GET /api/products
func (h *ProductHandler) GetProducts(c *gin.Context) {
	var products []models.Product

	result := config.GetPostgres().Find(&products)
	if result.Error != nil {
		logger.Error("failed to get products", zap.String("error", result.Error.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Products retrieved successfully",
		"products": products,
	})
}

// GET /api/products/:id
func (h *ProductHandler) GetProductByID(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	result := config.GetPostgres().First(&product, id)
	if result.Error != nil {
		logger.Warn("product not found", zap.String("id", id))
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data":    product,
	})
}

// POST /api/products
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var input struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required,gt=0"`
		Stock       int     `json:"stock" binding:"min=0"`
		Category    string  `json:"category"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product := models.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		Category:    input.Category,
	}

	result := config.GetPostgres().Create(&product)
	if result.Error != nil {
		logger.Error("failed to create product", zap.String("error", result.Error.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create product"})
		return
	}

	logger.Info("product created", zap.Uint("id", product.ID))

	c.JSON(http.StatusCreated, gin.H{
		"message": "product created",
		"data":    product,
	})
}

// PUT /api/products/:id
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")

	var product models.Product
	if result := config.GetPostgres().First(&product, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	var input struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"omitempty,gt=0"`
		Stock       int     `json:"stock" binding:"omitempty,min=0"`
		Category    string  `json:"category"`
		IsActive    *bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := config.GetPostgres().Model(&product).Updates(input)
	if result.Error != nil {
		logger.Error("failed to update product",
			zap.String("id", id),
			zap.String("error", result.Error.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update product"})
		return
	}

	logger.Info("Product Upated", zap.String("id", id))
	c.JSON(http.StatusOK, gin.H{
		"message": "product updated",
		"data":    product,
	})
}

// DELETE /api/products/:id
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	var product models.Product
	if result := config.GetPostgres().First(&product, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	// soft delete — gorm.Model otomatis isi DeletedAt, data tidak benar-benar dihapus
	config.GetPostgres().Delete(&product)

	logger.Info("Product Deleted", zap.String("id", id))
	c.JSON(http.StatusOK, gin.H{"message": "product deleted"})
}
