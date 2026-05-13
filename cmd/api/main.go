package main

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ---------- Модели ----------

type Department struct {
	ID        uint64       `gorm:"primaryKey" json:"id"`
	Name      string       `gorm:"not null;size:200" json:"name"`
	ParentID  *uint64      `json:"parent_id,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
	Children  []Department `gorm:"-" json:"children,omitempty"`
	Employees []Employee   `gorm:"-" json:"employees,omitempty"`
}

type Employee struct {
	ID           uint64     `gorm:"primaryKey" json:"id"`
	DepartmentID uint64     `gorm:"not null" json:"department_id"`
	FullName     string     `gorm:"not null;size:200" json:"full_name"`
	Position     string     `gorm:"not null;size:200" json:"position"`
	HiredAt      *time.Time `json:"hired_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ---------- Запросы ----------

type CreateDeptReq struct {
	Name     string  `json:"name" binding:"required"`
	ParentID *uint64 `json:"parent_id,omitempty"`
}

type UpdateDeptReq struct {
	Name     *string `json:"name,omitempty"`
	ParentID *uint64 `json:"parent_id,omitempty"`
}

type CreateEmpReq struct {
	FullName string     `json:"full_name" binding:"required"`
	Position string     `json:"position" binding:"required"`
	HiredAt  *time.Time `json:"hired_at,omitempty"`
}

type DeleteDeptReq struct {
	Mode                 string  `form:"mode" binding:"required,oneof=cascade reassign"`
	ReassignToDepartment *uint64 `form:"reassign_to_department_id"`
}

// ---------- Main ----------

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Warn("no .env file found")
	}

	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "postgres"
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host,
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		slog.Error("failed to connect to DB", "error", err)
		os.Exit(1)
	}

	// Автомиграция
	if err := db.AutoMigrate(&Department{}, &Employee{}); err != nil {
		slog.Error("failed to migrate", "error", err)
		os.Exit(1)
	}
	slog.Info("database migrated")

	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")

	// ---- Departments ----
	api.POST("/departments", func(c *gin.Context) {
		var req CreateDeptReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		req.Name = strings.TrimSpace(req.Name)
		if len(req.Name) < 1 || len(req.Name) > 200 {
			c.JSON(400, gin.H{"error": "name must be 1-200 characters"})
			return
		}

		// Проверка уникальности имени в рамках родителя
		var count int64
		db.Model(&Department{}).Where("name = ? AND parent_id = ?", req.Name, req.ParentID).Count(&count)
		if count > 0 {
			c.JSON(409, gin.H{"error": "department with this name already exists at same level"})
			return
		}

		if req.ParentID != nil {
			var parent Department
			if err := db.First(&parent, *req.ParentID).Error; err != nil {
				c.JSON(404, gin.H{"error": "parent department not found"})
				return
			}
		}

		dept := Department{Name: req.Name, ParentID: req.ParentID}
		if err := db.Create(&dept).Error; err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, dept)
	})

	api.GET("/departments/:id", func(c *gin.Context) {
		id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
		depth, _ := strconv.Atoi(c.DefaultQuery("depth", "1"))
		if depth < 1 {
			depth = 1
		}
		if depth > 5 {
			depth = 5
		}
		includeEmployees := c.DefaultQuery("include_employees", "true") == "true"

		var dept Department
		if err := db.First(&dept, id).Error; err != nil {
			c.JSON(404, gin.H{"error": "department not found"})
			return
		}

		result := dept
		if includeEmployees {
			var employees []Employee
			db.Where("department_id = ?", id).Order("created_at DESC").Find(&employees)
			result.Employees = employees
		}

		// Загрузка детей рекурсивно
		var loadChildren func(parentID uint64, currentDepth int)
		loadChildren = func(parentID uint64, currentDepth int) {
			if currentDepth <= 0 {
				return
			}
			var children []Department
			db.Where("parent_id = ?", parentID).Find(&children)
			for i := range children {
				if includeEmployees {
					var emps []Employee
					db.Where("department_id = ?", children[i].ID).Order("created_at DESC").Find(&emps)
					children[i].Employees = emps
				}
				loadChildren(children[i].ID, currentDepth-1)
			}
			// Привязываем детей к родителю
			for i := range result.Children {
				if result.Children[i].ID == parentID {
					result.Children[i].Children = children
					return
				}
			}
			if parentID == id {
				result.Children = children
			}
		}
		loadChildren(id, depth)

		c.JSON(200, result)
	})

	api.PATCH("/departments/:id", func(c *gin.Context) {
		id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

		var req UpdateDeptReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		var dept Department
		if err := db.First(&dept, id).Error; err != nil {
			c.JSON(404, gin.H{"error": "department not found"})
			return
		}

		if req.Name != nil {
			name := strings.TrimSpace(*req.Name)
			if len(name) < 1 || len(name) > 200 {
				c.JSON(400, gin.H{"error": "name must be 1-200 characters"})
				return
			}
			var count int64
			db.Model(&Department{}).Where("name = ? AND parent_id = ? AND id != ?", name, dept.ParentID, id).Count(&count)
			if count > 0 {
				c.JSON(409, gin.H{"error": "department with this name already exists at same level"})
				return
			}
			dept.Name = name
		}

		if req.ParentID != nil {
			if *req.ParentID == id {
				c.JSON(400, gin.H{"error": "department cannot be its own parent"})
				return
			}
			// Проверка на цикл
			var count int64
			db.Raw(`
                WITH RECURSIVE tree AS (
                    SELECT id, parent_id FROM departments WHERE id = ?
                    UNION ALL
                    SELECT d.id, d.parent_id FROM departments d
                    INNER JOIN tree t ON d.parent_id = t.id
                )
                SELECT COUNT(*) FROM tree WHERE id = ?
            `, id, *req.ParentID).Scan(&count)
			if count > 0 {
				c.JSON(409, gin.H{"error": "cannot move department into its own descendant"})
				return
			}

			if *req.ParentID != 0 {
				var parent Department
				if err := db.First(&parent, *req.ParentID).Error; err != nil {
					c.JSON(404, gin.H{"error": "parent department not found"})
					return
				}
			}
			dept.ParentID = req.ParentID
		}

		db.Save(&dept)
		c.JSON(200, dept)
	})

	api.DELETE("/departments/:id", func(c *gin.Context) {
		id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

		var req DeleteDeptReq
		if err := c.ShouldBindQuery(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		var dept Department
		if err := db.First(&dept, id).Error; err != nil {
			c.JSON(404, gin.H{"error": "department not found"})
			return
		}

		if req.Mode == "reassign" {
			if req.ReassignToDepartment == nil {
				c.JSON(400, gin.H{"error": "reassign_to_department_id is required for reassign mode"})
				return
			}
			var target Department
			if err := db.First(&target, *req.ReassignToDepartment).Error; err != nil {
				c.JSON(404, gin.H{"error": "target department not found"})
				return
			}
			// Перемещаем сотрудников
			db.Model(&Employee{}).Where("department_id = ?", id).Update("department_id", *req.ReassignToDepartment)
			// Удаляем подразделение
			db.Delete(&dept)
			c.Status(204)
			return
		}

		// cascade — удаляем всё
		db.Where("parent_id = ?", id).Delete(&Department{})
		db.Delete(&dept)
		c.Status(204)
	})

	// ---- Employees ----
	api.POST("/departments/:id/employees", func(c *gin.Context) {
		deptID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

		var req CreateEmpReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		req.FullName = strings.TrimSpace(req.FullName)
		req.Position = strings.TrimSpace(req.Position)
		if len(req.FullName) < 1 || len(req.FullName) > 200 {
			c.JSON(400, gin.H{"error": "full_name must be 1-200 characters"})
			return
		}
		if len(req.Position) < 1 || len(req.Position) > 200 {
			c.JSON(400, gin.H{"error": "position must be 1-200 characters"})
			return
		}

		var dept Department
		if err := db.First(&dept, deptID).Error; err != nil {
			c.JSON(404, gin.H{"error": "department not found"})
			return
		}

		emp := Employee{
			DepartmentID: deptID,
			FullName:     req.FullName,
			Position:     req.Position,
			HiredAt:      req.HiredAt,
		}
		db.Create(&emp)
		c.JSON(201, emp)
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	slog.Info("server starting", "port", port)
	r.Run(":" + port)
}
