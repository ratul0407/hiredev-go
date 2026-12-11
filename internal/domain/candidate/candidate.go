package candidate

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/ratul0407/hiredev-go/internal/domain"
)

var (
	ErrInvalidUser = errors.New("Invalid User properties")
)

type Candidate struct {
	user       *domain.User
	role       domain.UserRole
	isDeleted  bool
	isVerified bool
	createdAt  time.Time
	updatedAt  time.Time
}

func NewCandidate(name string, email string, password string) (*Candidate, error) {
	u, err := domain.NewUser(name, email, password)
	if err != nil {
		return nil, ErrInvalidUser
	}
	return &Candidate{
		user:       u,
		role:       domain.RoleCandidate,
		isDeleted:  false,
		isVerified: false,
		createdAt:  time.Now().UTC(),
		updatedAt:  time.Now().UTC(),
	}, nil
}

func GetID(c *Candidate) uuid.UUID {
	return c.user.ID
}
func GetEmail(c *Candidate) string {
	return c.user.Email
}
func GetName(c *Candidate) string {
	return c.user.Name
}
