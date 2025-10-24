package mapper

import (
	"github.com/wayar/golang-monorepo-multiservice-starter/services/user-service/domain"
)

// UserDTO represents user data transfer object (without sensitive data)
type UserDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// UserMapper handles mapping between domain and DTO
type UserMapper struct{}

// NewUserMapper creates a new user mapper
func NewUserMapper() *UserMapper {
	return &UserMapper{}
}

// ToDTO converts domain.User to UserDTO (removes password)
func (m *UserMapper) ToDTO(user *domain.User) *UserDTO {
	if user == nil {
		return nil
	}
	
	return &UserDTO{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// ToDTOList converts slice of domain.User to slice of UserDTO
func (m *UserMapper) ToDTOList(users []*domain.User) []*UserDTO {
	if users == nil {
		return []*UserDTO{}
	}
	
	dtos := make([]*UserDTO, len(users))
	for i, user := range users {
		dtos[i] = m.ToDTO(user)
	}
	
	return dtos
}
