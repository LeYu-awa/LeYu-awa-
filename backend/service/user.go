package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

type CreateUserInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	RoleID   uint   `json:"role_id"`
	TeamID   *int   `json:"team_id"`
}

type UpdateUserInput struct {
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	RoleID uint   `json:"role_id"`
	TeamID *int   `json:"team_id"`
	Status int    `json:"status"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type ChangePasswordInput struct {
	UserID      uint
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) GetUserByIDString(idStr string) (*models.User, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	return s.repo.FindByID(uint(id))
}

func (s *UserService) CreateUser(input CreateUserInput) (*models.User, error) {
	user := &models.User{
		Username: input.Username,
		Password: input.Password,
		Email:    input.Email,
		Phone:    input.Phone,
		RoleID:   input.RoleID,
		TeamID:   input.TeamID,
		Status:   1,
	}
	if user.RoleID == 0 {
		roleID, err := s.resolveDefaultUserRoleID()
		if err != nil {
			return nil, err
		}
		user.RoleID = roleID
	}
	err := s.repo.Create(user)
	return user, err
}

func (s *UserService) UpdateUser(id uint, input UpdateUserInput) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{
		"email":   input.Email,
		"phone":   input.Phone,
		"role_id": input.RoleID,
		"team_id": input.TeamID,
		"status":  input.Status,
	}

	for k, v := range updates {
		if k == "team_id" {
			s.repo.DB.Model(user).Update(k, v)
			continue
		}
		if v != "" && v != 0 {
			s.repo.DB.Model(user).Update(k, v)
		}
	}

	return s.repo.FindByID(id)
}

func (s *UserService) UpdateUserUser(idStr string, input UpdateUserInput) (*models.User, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	return s.UpdateUser(uint(id), input)
}

func (s *UserService) DeleteUser(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.Delete(uint(id))
}

func (s *UserService) Login(input LoginInput) (*models.User, error) {
	user, err := s.repo.FindByUsername(input.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if user.Status != 1 {
		return nil, errors.New("user disabled")
	}

	if !verifyPassword(input.Password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (s *UserService) ChangePassword(input ChangePasswordInput) error {
	user, err := s.repo.FindByID(input.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	if !verifyPassword(input.OldPassword, user.Password) {
		return errors.New("old password is incorrect")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hash)
	return s.repo.Update(user)
}

func (s *UserService) ResolveRegisterIdentity(module string) (uint, *int, error) {
	normalized := strings.TrimSpace(strings.ToLower(module))
	identity, ok := models.DefaultRegisterIdentities()[normalized]
	if !ok {
		return 0, nil, errors.New("module must be planner, workshop, quality, warehouse, or production")
	}

	var role models.Role
	if err := s.repo.DB.Where("role_name = ?", identity.RoleName).First(&role).Error; err != nil {
		return 0, nil, err
	}

	var team models.Team
	var lastErr error
	for _, teamName := range identity.TeamNames {
		if err := s.repo.DB.Where("team_name = ?", teamName).First(&team).Error; err == nil {
			teamID := team.TeamID
			return uint(role.RoleID), &teamID, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil, err
		} else {
			lastErr = err
		}
	}

	if lastErr != nil {
		return 0, nil, lastErr
	}

	return 0, nil, errors.New("default team not found")
}

func (s *UserService) resolveDefaultUserRoleID() (uint, error) {
	for _, roleName := range models.DefaultUserRoleLookupNames() {
		var role models.Role
		if err := s.repo.DB.Where("role_name = ?", roleName).First(&role).Error; err == nil {
			return uint(role.RoleID), nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, err
		}
	}

	return 0, errors.New("default user role not found")
}

func verifyPassword(plainText string, stored string) bool {
	if plainText == "" || stored == "" {
		return false
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored), []byte(plainText)); err == nil {
		return true
	}
	return plainText == stored
}
