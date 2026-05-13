package service

import (
	"errors"
	"org-structure-api/internal/models"
	"org-structure-api/internal/repository"
	"strings"
)

type DepartmentService struct {
	repo *repository.DepartmentRepository
}

func NewDepartmentService(repo *repository.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(req models.CreateDepartmentRequest) (*models.Department, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 1 || len(name) > 200 {
		return nil, errors.New("name must be 1-200 characters")
	}

	unique, err := s.repo.CheckUniqueName(name, req.ParentID, 0)
	if err != nil {
		return nil, err
	}
	if !unique {
		return nil, errors.New("department with this name already exists at same level")
	}

	dept := &models.Department{
		Name:     name,
		ParentID: req.ParentID,
	}

	if req.ParentID != nil {
		parent, err := s.repo.GetByID(*req.ParentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, errors.New("parent department not found")
		}
	}

	err = s.repo.Create(dept)
	return dept, err
}

func (s *DepartmentService) Update(id uint64, req models.UpdateDepartmentRequest) (*models.Department, error) {
	dept, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if dept == nil {
		return nil, errors.New("department not found")
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if len(name) < 1 || len(name) > 200 {
			return nil, errors.New("name must be 1-200 characters")
		}
		unique, err := s.repo.CheckUniqueName(name, dept.ParentID, id)
		if err != nil {
			return nil, err
		}
		if !unique {
			return nil, errors.New("department with this name already exists at same level")
		}
		dept.Name = name
	}

	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, errors.New("department cannot be its own parent")
		}

		descendant, err := s.repo.IsDescendant(id, *req.ParentID)
		if err != nil {
			return nil, err
		}
		if descendant {
			return nil, errors.New("cannot move department into its own descendant")
		}

		if *req.ParentID != 0 {
			parent, err := s.repo.GetByID(*req.ParentID)
			if err != nil {
				return nil, err
			}
			if parent == nil {
				return nil, errors.New("parent department not found")
			}
		}

		dept.ParentID = req.ParentID
	}

	err = s.repo.Update(dept)
	return dept, err
}

func (s *DepartmentService) Delete(id uint64, mode string, reassignTo *uint64) error {
	dept, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if dept == nil {
		return errors.New("department not found")
	}

	if mode == "reassign" {
		if reassignTo == nil {
			return errors.New("reassign_to_department_id is required for reassign mode")
		}

		targetDept, err := s.repo.GetByID(*reassignTo)
		if err != nil {
			return err
		}
		if targetDept == nil {
			return errors.New("target department not found")
		}

		if err := s.repo.ReassignEmployees(id, *reassignTo); err != nil {
			return err
		}
		return s.repo.Delete(id)
	}

	// cascade
	return s.repo.DeleteWithChildren(id)
}

func (s *DepartmentService) GetByID(id uint64, depth int, includeEmployees bool) (map[string]interface{}, error) {
	dept, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if dept == nil {
		return nil, errors.New("department not found")
	}

	result := map[string]interface{}{
		"id":         dept.ID,
		"name":       dept.Name,
		"parent_id":  dept.ParentID,
		"created_at": dept.CreatedAt,
	}

	if includeEmployees {
		// Здесь потом добавим сотрудников через EmployeeRepository
		result["employees"] = []interface{}{}
	}

	if depth > 0 {
		children, err := s.getChildren(dept.ID, depth-1, includeEmployees)
		if err != nil {
			return nil, err
		}
		result["children"] = children
	}

	return result, nil
}

func (s *DepartmentService) getChildren(parentID uint64, depth int, includeEmployees bool) ([]map[string]interface{}, error) {
	// Здесь нужно получать детей через репозиторий
	// Пока возвращаем пустой массив
	return []map[string]interface{}{}, nil
}
