package service

import (
	"org-structure-api/internal/models"
	"testing"
)

type mockDeptRepo struct {
	departments map[uint64]*models.Department
	lastID      uint64
}

func (m *mockDeptRepo) Create(dept *models.Department) error {
	m.lastID++
	dept.ID = m.lastID
	m.departments[dept.ID] = dept
	return nil
}

func (m *mockDeptRepo) GetByID(id uint64) (*models.Department, error) {
	if dept, ok := m.departments[id]; ok {
		return dept, nil
	}
	return nil, nil
}

func (m *mockDeptRepo) CheckUniqueName(name string, parentID *uint64, excludeID uint64) (bool, error) {
	for _, dept := range m.departments {
		if dept.Name == name {
			if parentID == nil && dept.ParentID == nil {
				return false, nil
			}
			if parentID != nil && dept.ParentID != nil && *dept.ParentID == *parentID {
				return false, nil
			}
		}
	}
	return true, nil
}

func TestCreateDepartment(t *testing.T) {
	repo := &mockDeptRepo{
		departments: make(map[uint64]*models.Department),
	}
	svc := &DepartmentService{repo: repo}

	req := models.CreateDepartmentRequest{
		Name: "IT Department",
	}

	dept, err := svc.Create(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if dept.Name != "IT Department" {
		t.Errorf("expected IT Department, got %s", dept.Name)
	}

	if dept.ID != 1 {
		t.Errorf("expected ID 1, got %d", dept.ID)
	}
}

func TestCreateDuplicateDepartment(t *testing.T) {
	repo := &mockDeptRepo{
		departments: make(map[uint64]*models.Department),
	}
	svc := &DepartmentService{repo: repo}

	req := models.CreateDepartmentRequest{Name: "HR"}
	svc.Create(req)

	_, err := svc.Create(req)
	if err == nil {
		t.Error("expected error for duplicate department, got nil")
	}
}
