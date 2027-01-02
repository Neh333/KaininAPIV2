package model

// UserRole mirrors the RoleID values in the roles table.
type UserRole int64

const (
	UserRoleCustomer    UserRole = 1
	UserRoleAdmin       UserRole = 2
	UserRoleFulfillment UserRole = 3
)

func (r UserRole) IsAdmin() bool {
	return r == UserRoleAdmin
}

// IsOrderStaff reports whether the role may manage orders, tracking and refunds.
func (r UserRole) IsOrderStaff() bool {
	return r == UserRoleAdmin || r == UserRoleFulfillment
}
