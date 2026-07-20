package controllers

import (
	"net/http"
	"strconv"

	"ecommerce-backend-go/internal/dtos"
	"ecommerce-backend-go/internal/models"
	"ecommerce-backend-go/internal/services"

	"github.com/gin-gonic/gin"
)

type ReceiptController struct {
	service *services.ReceiptService
}

func NewReceiptController() *ReceiptController {
	return &ReceiptController{service: services.NewReceiptService()}
}

// CreateReceipt godoc
// @Summary Create a receipt
// @Description Create a new receipt/order
// @Tags receipts
// @Accept json
// @Produce json
// @Param receipt body dtos.CreateReceiptDTO true "Receipt Data"
// @Security BearerAuth
// @Success 201 {object} dtos.ReceiptResponseDTO
// @Failure 400,401 {object} map[string]string
// @Router /api/receipts [post]
func (ctrl *ReceiptController) CreateReceipt(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := uint(userIDVal.(float64)) // JWT claims are float64 by default

	var dto dtos.CreateReceiptDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	receipt, err := ctrl.service.CreateReceipt(userID, dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, mapReceiptToDTO(receipt))
}

// GetAllReceipts godoc
// @Summary List all receipts
// @Description Get a list of all receipts
// @Tags receipts
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dtos.ReceiptResponseDTO
// @Router /api/receipts [get]
func (ctrl *ReceiptController) GetAllReceipts(c *gin.Context) {
	receipts, err := ctrl.service.GetAllReceipts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []dtos.ReceiptResponseDTO
	for _, r := range receipts {
		response = append(response, mapReceiptToDTO(&r))
	}
	if response == nil {
		response = []dtos.ReceiptResponseDTO{}
	}

	c.JSON(http.StatusOK, response)
}

// GetReceipt godoc
// @Summary Get receipt by ID
// @Description Get a specific receipt by its ID
// @Tags receipts
// @Produce json
// @Param id path int true "Receipt ID"
// @Security BearerAuth
// @Success 200 {object} dtos.ReceiptResponseDTO
// @Failure 400,404 {object} map[string]string
// @Router /api/receipts/{id} [get]
func (ctrl *ReceiptController) GetReceipt(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	receipt, err := ctrl.service.GetReceipt(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, mapReceiptToDTO(receipt))
}

// GetUserReceipts godoc
// @Summary Get receipts by user ID
// @Description Get a list of receipts for a specific user
// @Tags receipts
// @Produce json
// @Param userId path int true "User ID"
// @Security BearerAuth
// @Success 200 {array} dtos.ReceiptResponseDTO
// @Failure 400 {object} map[string]string
// @Router /api/receipts/user/{userId} [get]
func (ctrl *ReceiptController) GetUserReceipts(c *gin.Context) {
	userIDParam := c.Param("userId")
	userID, err := strconv.ParseUint(userIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return
	}

	receipts, err := ctrl.service.GetUserReceipts(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []dtos.ReceiptResponseDTO
	for _, r := range receipts {
		response = append(response, mapReceiptToDTO(&r))
	}
	if response == nil {
		response = []dtos.ReceiptResponseDTO{}
	}

	c.JSON(http.StatusOK, response)
}

// DeleteReceipt godoc
// @Summary Delete receipt
// @Description Delete a receipt by ID
// @Tags receipts
// @Produce json
// @Param id path int true "Receipt ID"
// @Security BearerAuth
// @Success 204 "No Content"
// @Failure 400,404 {object} map[string]string
// @Router /api/receipts/{id} [delete]
func (ctrl *ReceiptController) DeleteReceipt(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	err = ctrl.service.DeleteReceipt(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// helper to map model to dto
func mapReceiptToDTO(receipt *models.Receipt) dtos.ReceiptResponseDTO {
	dto := dtos.ReceiptResponseDTO{
		ID:        receipt.ID,
		UserID:    receipt.UserID,
		Total:     receipt.Total,
		CreatedAt: receipt.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	for _, item := range receipt.Items {
		dto.Items = append(dto.Items, dtos.ReceiptItemResponseDTO{
			ID:        item.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			Subtotal:  item.Subtotal,
		})
	}
	if dto.Items == nil {
		dto.Items = []dtos.ReceiptItemResponseDTO{}
	}

	return dto
}
