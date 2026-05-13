package handler

import (
	"log/slog"
	"net/http"
	"org-structure-api/internal/models"
	"org-structure-api/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DepartmentHandler struct {
	service *service.DepartmentService
	logger  *slog.Logger
}

func NewDepartmentHandler(s *service.DepartmentService, logger *slog.Logger) *DepartmentHandler {
	return &DepartmentHandler{service: s, logger: logger}
}

func (h *DepartmentHandler) Create(c *gin.Context) {
	var req models.CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dept, err := h.service.Create(req)
	if err != nil {
		h.logger.Error("failed to create department", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dept)
}

func (h *DepartmentHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	depth, _ := strconv.Atoi(c.DefaultQuery("depth", "1"))
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}

	includeEmployees := c.DefaultQuery("include_employees", "true") == "true"

	result, err := h.service.GetByID(id, depth, includeEmployees)
	if err != nil {
		h.logger.Error("failed to get department", "error", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *DepartmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req models.UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dept, err := h.service.Update(id, req)
	if err != nil {
		h.logger.Error("failed to update department", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dept)
}

func (h *DepartmentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req models.DeleteRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.service.Delete(id, req.Mode, req.ReassignToDepartment)
	if err != nil {
		h.logger.Error("failed to delete department", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
