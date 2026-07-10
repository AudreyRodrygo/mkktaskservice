package domain

import "time"

type Team struct {
	ID        int64
	Name      string
	CreatedBy int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TeamMember struct {
	ID        int64
	TeamID    int64
	UserID    int64
	Role      Role
	CreatedAt time.Time
}

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type TeamWithRole struct {
	Team
	Role Role
}

var roleRank = map[Role]int{RoleMember: 1, RoleAdmin: 2, RoleOwner: 3}

func (r Role) AtLeast(min Role) bool {
	return roleRank[r] >= roleRank[min]
}
