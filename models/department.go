package models

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/model"
)

// Department is a unit of the employer. It maps the "Department" table the
// legacy Prisma schema owns.
type Department struct {
	model.Model

	ID             string    `json:"id" db:"id"`
	OrganizationID string    `json:"organization_id" db:"organizationId"`
	Name           string    `json:"name" db:"name"`
	Code           string    `json:"code" db:"code"`
	ManagerID      *string   `json:"manager_id,omitempty" db:"managerId"`
	CreatedAt      time.Time `json:"created_at" db:"createdAt"`
	UpdatedAt      time.Time `json:"updated_at" db:"updatedAt"`

	// Organization is the employer the department belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns.
func (Department) TableName() string {
	return "Department"
}

// ManagedDepartment returns the department a department manager manages.
//
// The manager is the user the department names, the employee the department
// names, or, failing both, the department the manager's own employee record
// belongs to. It returns nil when the user manages no department.
func ManagedDepartment(ctx context.Context, user *User) (*Department, error) {
	department, err := model.Query[Department]().
		Where("organizationId", "=", user.OrganizationID).
		WhereGroup(func(query *model.Builder[Department]) *model.Builder[Department] {
			query = query.Where("managerId", "=", user.ID)
			if user.EmployeeID != nil {
				query = query.OrWhere("managerId", "=", *user.EmployeeID)
			}

			return query
		}).
		First(ctx)
	if err == nil {
		return &department, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	if user.EmployeeID == nil {
		return nil, nil
	}

	employee, err := model.Query[Employee]().
		Where("id", "=", *user.EmployeeID).
		Where("organizationId", "=", user.OrganizationID).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &Department{ID: employee.DepartmentID}, nil
}
