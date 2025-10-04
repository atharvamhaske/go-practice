package user

import "github.com/atharvamhaske/go-practice/internal/factory"

type Service struct {
	factory factory.Factory
}

func NewService(f factory.Factory) *Service {
	return &Service{factory: f}
}

func (s *Service) CreateUser(name string) {
	db := s.factory.CreateDBClient()
	db.SaveUser(name)
}

func (s *Service) GetUser(name string) string {
	db := s.factory.CreateDBClient()
	return db.GetUser(name)
}
