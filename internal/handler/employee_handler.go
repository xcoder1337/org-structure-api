package handler

import (
	"log/slog"
	"net/http"
	"org-structure-api/internal/models"
	"org-structure-api/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type EmployeeHandler struct {
	service *service.EmployeeService
	logger  *slog.Logger
}

func NewEmployeeHandler(s *service.EmployeeService, logger *slog.Logger) *EmployeeHandler {
	return &EmployeeHandler{service: s, logger: logger}
}

func (h *EmployeeHandler) Create(c *gin.Context) {
	deptID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid department id"})
		return
	}

	var req models.CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	emp, err := h.service.Create(deptID, req)
	if err != nil {
		h.logger.Error("failed to create employee", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, emp)
}
