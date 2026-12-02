package services

import (
	"errors"
	"highload-service/models"
	"strings"
	"sync"
)

var (
	ErrUserNotFound = errors.New("User not found")
	ErrEmailExists  = errors.New("User with this email already exists")
)

type UserService struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID int
}

func NewUserService() *UserService {
	return &UserService{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

func (s *UserService) Create(user models.User) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalizedEmail := strings.ToLower(strings.TrimSpace(user.Email))
	for _, existing := range s.users {
		if strings.ToLower(existing.Email) == normalizedEmail {
			return models.User{}, ErrEmailExists
		}
	}
	user.ID = s.nextID
	user.Email = normalizedEmail
	s.nextID++
	s.users[user.ID] = user
	return user, nil
}

func (s *UserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]models.User, 0, len(s.users))

	for _, item := range s.users {
		result = append(result, item)
	}

	return result
}

func (s *UserService) GetByID(id int) (models.User, error) {
	s.mu.RLock()
	user, ok := s.users[id]
	s.mu.RUnlock()

	if !ok {
		return models.User{}, ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) UpdateById(id int, updated models.User) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.users[id]
	if !ok {
		return models.User{}, ErrUserNotFound
	}
	if updated.Name != "" {
		existing.Name = updated.Name
	}
	if updated.Email != "" {
		normalizedEmail := strings.ToLower(strings.TrimSpace(updated.Email))
		for otherID, u := range s.users {
			if otherID != id && strings.ToLower(u.Email) == normalizedEmail {
				return models.User{}, ErrEmailExists
			}
		}
		existing.Email = normalizedEmail
	}
	s.users[id] = existing
	return existing, nil
}

func (s *UserService) DeleteById(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return ErrUserNotFound
	}
	delete(s.users, id)
	return nil
}
