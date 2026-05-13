package repository

import (
	"errors"
	"org-structure-api/internal/models"

	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) Create(dept *models.Department) error {
	return r.db.Create(dept).Error
}

func (r *DepartmentRepository) GetByID(id uint64) (*models.Department, error) {
	var dept models.Department
	err := r.db.First(&dept, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &dept, err
}

func (r *DepartmentRepository) Update(dept *models.Department) error {
	return r.db.Save(dept).Error
}

func (r *DepartmentRepository) Delete(id uint64) error {
	return r.db.Delete(&models.Department{}, id).Error
}

func (r *DepartmentRepository) DeleteWithChildren(id uint64) error {
	return r.db.Where("id = ? OR parent_id = ?", id, id).Delete(&models.Department{}).Error
}

func (r *DepartmentRepository) ReassignEmployees(oldDeptID, newDeptID uint64) error {
	return r.db.Model(&models.Employee{}).Where("department_id = ?", oldDeptID).Update("department_id", newDeptID).Error
}

func (r *DepartmentRepository) CheckUniqueName(name string, parentID *uint64, excludeID uint64) (bool, error) {
	var count int64
	query := r.db.Model(&models.Department{}).Where("name = ? AND parent_id = ?", name, parentID)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.Count(&count).Error
	return count == 0, err
}

func (r *DepartmentRepository) IsDescendant(ancestorID, descendantID uint64) (bool, error) {
	var count int64
	err := r.db.Raw(`
        WITH RECURSIVE tree AS (
            SELECT id, parent_id FROM departments WHERE id = ?
            UNION ALL
            SELECT d.id, d.parent_id FROM departments d
            INNER JOIN tree t ON d.parent_id = t.id
        )
        SELECT COUNT(*) FROM tree WHERE id = ?
    `, descendantID, ancestorID).Scan(&count).Error
	return count > 0, err
}
