package models

import (
	"time"
)

type Employee struct {
	ID           uint64     `gorm:"primaryKey" json:"id"`
	DepartmentID uint64     `gorm:"not null" json:"department_id"`
	FullName     string     `gorm:"not null;size:200" json:"full_name"`
	Position     string     `gorm:"not null;size:200" json:"position"`
	HiredAt      *time.Time `json:"hired_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`

	Department Department `gorm:"foreignKey:DepartmentID" json:"-"`
}

type CreateEmployeeRequest struct {
	FullName string     `json:"full_name" binding:"required"`
	Position string     `json:"position" binding:"required"`
	HiredAt  *time.Time `json:"hired_at,omitempty"`
}

type DeleteRequest struct {
	Mode                 string  `form:"mode" binding:"required,oneof=cascade reassign"`
	ReassignToDepartment *uint64 `form:"reassign_to_department_id"`
}
