package service

import "your-service/internal/repository"

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo}
}

func (s *UserService) GetUsers() ([]repository.User, error) {
	return s.repo.FindAll()
}
