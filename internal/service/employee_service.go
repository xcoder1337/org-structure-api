package service

import (
	"errors"
	"org-structure-api/internal/models"
	"org-structure-api/internal/repository"
	"strings"
)

type EmployeeService struct {
	empRepo  *repository.EmployeeRepository
	deptRepo *repository.DepartmentRepository
}

func NewEmployeeService(empRepo *repository.EmployeeRepository, deptRepo *repository.DepartmentRepository) *EmployeeService {
	return &EmployeeService{
		empRepo:  empRepo,
		deptRepo: deptRepo,
	}
}

func (s *EmployeeService) Create(deptID uint64, req models.CreateEmployeeRequest) (*models.Employee, error) {
	// Проверяем, существует ли подразделение
	dept, err := s.deptRepo.GetByID(deptID)
	if err != nil {
		return nil, err
	}
	if dept == nil {
		return nil, errors.New("department not found")
	}

	// Валидация full_name
	fullName := strings.TrimSpace(req.FullName)
	if len(fullName) < 1 || len(fullName) > 200 {
		return nil, errors.New("full_name must be 1-200 characters")
	}

	// Валидация position
	position := strings.TrimSpace(req.Position)
	if len(position) < 1 || len(position) > 200 {
		return nil, errors.New("position must be 1-200 characters")
	}

	emp := &models.Employee{
		DepartmentID: deptID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      req.HiredAt,
	}

	err = s.empRepo.Create(emp)
	return emp, err
}
