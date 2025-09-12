package handlers

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"base/constants"
	"base/models"
	"base/modules/context"
	"base/services"
)

type TransactionHandlers struct {
	service *services.TransactionService
}

func NewTransactionHandlers() *TransactionHandlers {
	return &TransactionHandlers{
		service: services.NewTransactionService(),
	}
}

func (h *TransactionHandlers) CreateTransaction(ctx *context.ApiContext) {
	var req models.TransactionCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}

	if !constants.IsValidCategory(req.Category) {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": fmt.Sprintf("Invalid category '%s'. Please select from predefined categories.", req.Category),
		})
		return
	}

	transaction, err := h.service.Create(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, transaction)
}

func (h *TransactionHandlers) GetTransaction(ctx *context.ApiContext) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid transaction ID"})
		return
	}

	transaction, err := h.service.GetByID(ctx.Request.Context(), id)
	if err != nil {
		if err.Error() == "transaction not found" {
			ctx.JSON(http.StatusNotFound, map[string]interface{}{"error": "transaction not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, transaction)
}

func (h *TransactionHandlers) UpdateTransaction(ctx *context.ApiContext) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid transaction ID"})
		return
	}

	var req models.TransactionUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}

	transaction, err := h.service.Update(ctx.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "transaction not found" {
			ctx.JSON(http.StatusNotFound, map[string]interface{}{"error": "transaction not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, transaction)
}

func (h *TransactionHandlers) DeleteTransaction(ctx *context.ApiContext) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid transaction ID"})
		return
	}

	err = h.service.Delete(ctx.Request.Context(), id)
	if err != nil {
		if err.Error() == "transaction not found" {
			ctx.JSON(http.StatusNotFound, map[string]interface{}{"error": "transaction not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}

func (h *TransactionHandlers) ListTransactions(ctx *context.ApiContext) {
	var req models.TransactionListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	response, err := h.service.List(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *TransactionHandlers) GetAnalytics(ctx *context.ApiContext) {
	var req models.AnalyticsRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}

	response, err := h.service.GetAnalytics(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *TransactionHandlers) GetCategories(ctx *context.ApiContext) {
	categories := constants.GetCategories()
	ctx.JSON(http.StatusOK, categories)
}

func (h *TransactionHandlers) ExportCSV(ctx *context.ApiContext) {
	var req models.TransactionListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}

	req.Page = 1
	req.PageSize = 10000

	response, err := h.service.List(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	csvContent := "ID,Amount,Description,Category,Type,Date,Created At,Updated At\n"
	for _, tx := range response.Transactions {
		csvContent += fmt.Sprintf("%s,%.2f,%s,%s,%s,%s,%s,%s\n",
			tx.ID.String(),
			tx.Amount,
			tx.Description,
			tx.Category,
			tx.Type,
			tx.Date.Format("2006-01-02"),
			tx.CreatedAt.Format("2006-01-02 15:04:05"),
			tx.UpdatedAt.Format("2006-01-02 15:04:05"),
		)
	}

	ctx.Header("Content-Type", "text/csv")
	ctx.Header("Content-Disposition", "attachment; filename=transactions.csv")
	ctx.String(http.StatusOK, csvContent)
}
