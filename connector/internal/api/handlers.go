package api

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"sqlconnector/internal/db"
	"sqlconnector/internal/models"
)

type Handler struct {
	DB *sql.DB
}

// Request/Response structures
type FindRequest struct {
	Model   string                 `json:"model" binding:"required"`
	Filters map[string]interface{} `json:"filters" binding:"required"`
}

type CreateRequest struct {
	Model string                 `json:"model" binding:"required"`
	Data  map[string]interface{} `json:"data" binding:"required"`
}

type UpdateRequest struct {
	Model   string                 `json:"model" binding:"required"`
	Filters map[string]interface{} `json:"filters" binding:"required"`
	Data    map[string]interface{} `json:"data" binding:"required"`
}

type DeleteRequest struct {
	Model   string                 `json:"model" binding:"required"`
	Filters map[string]interface{} `json:"filters" binding:"required"`
}

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Health check endpoint
func (h *Handler) HealthCheck(c *gin.Context) {
	err := h.DB.Ping()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, Response{
			Success: false,
			Error:   "Database connection failed",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "Service is healthy",
		Data: map[string]string{
			"status": "ok",
			"database": "connected",
		},
	})
}

// Find records (READ)
func (h *Handler) Find(c *gin.Context) {
	var req FindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	rows, err := db.FindRecord(h.DB, req.Model, req.Filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to find records: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get columns: " + err.Error(),
		})
		return
	}

	// Parse results
	var results []map[string]interface{}
	for rows.Next() {
		// Create a slice of interface{} to hold each column value
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			c.JSON(http.StatusInternalServerError, Response{
				Success: false,
				Error:   "Failed to scan row: " + err.Error(),
			})
			return
		}

		// Create a map for this row
		rowMap := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			// Convert []byte to string for better JSON representation
			if b, ok := val.([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = val
			}
		}
		results = append(results, rowMap)
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "Records retrieved successfully",
		Data: map[string]interface{}{
			"count":   len(results),
			"columns": columns,
			"records": results,
		},
	})
}

// Create record (CREATE)
func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	err := db.CreateRecord(h.DB, req.Model, req.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to create record: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Success: true,
		Message: "Record created successfully",
	})
}

// Get model info
func (h *Handler) GetModelInfo(c *gin.Context) {
	modelName := c.Param("model")

	tableName, err := models.GetEncryptedTableName(modelName)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{
			Success: false,
			Error:   "Model not found: " + err.Error(),
		})
		return
	}

	fields, err := models.GetAllFields(modelName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get fields: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"model":      modelName,
			"table":      tableName,
			"fields":     fields,
			"fieldCount": len(fields),
		},
	})
}

// Update record (UPDATE)
func (h *Handler) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	rowsAffected, err := db.UpdateRecord(h.DB, req.Model, req.Filters, req.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to update record: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "Record(s) updated successfully",
		Data: map[string]interface{}{
			"rowsAffected": rowsAffected,
		},
	})
}

// Delete record (DELETE)
func (h *Handler) Delete(c *gin.Context) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	rowsAffected, err := db.DeleteRecord(h.DB, req.Model, req.Filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to delete record: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "Record(s) deleted successfully",
		Data: map[string]interface{}{
			"rowsAffected": rowsAffected,
		},
	})
}

// List all available models
func (h *Handler) ListModels(c *gin.Context) {
	// This would require adding a function to models package to list all models
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "305 models available",
		Data: map[string]interface{}{
			"message": "Use GET /api/model/:modelName to get details about a specific model",
			"examples": []string{
				"AqueductProject",
				"ShapeFile",
				"ShapeFileLayer",
			},
		},
	})
}

