package service

import (
	"errors"
	"labgate/internal/repo"
	"strings"
)

// 成员业务： 前端增加业务 和 前端展示展示
type PeopleService struct {
	repo *repo.Repo
	auth *AdminAuth
}

func NewPeopleService(r *repo.Repo, a *AdminAuth) *PeopleService {
	return &PeopleService{}
}

// List
func (s *PeopleService) List() ([]repo.People, error) {
	return s.repo.ListPeople()
}

// Add
func (s *PeopleService) Add(pin, name string) error {
	if err := s.auth.Verify(pin); err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("empty name")
	}
	person := &repo.People{
		Name: name,
	}
	return s.repo.CreatePeople(person)
}
