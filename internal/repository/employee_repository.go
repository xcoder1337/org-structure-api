package repository

import (
	"org-structure-api/internal/models"

	"gorm.io/gorm"
)

type EmployeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) Create(emp *models.Employee) error {
	return r.db.Create(emp).Error
}

func (r *EmployeeRepository) GetByDepartmentID(deptID uint64) ([]models.Employee, error) {
	var employees []models.Employee
	err := r.db.Where("department_id = ?", deptID).Order("created_at DESC").Find(&employees).Error
	return employees, err
}
