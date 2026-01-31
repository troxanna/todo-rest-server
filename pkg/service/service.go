package service

import "github.com/troxanna/todo-rest-server/pkg/repository"

type Authorization interface {

}

type List interface {
	
}

type Task interface {
	
}

type Service struct {
	Authorization
	List
	Task
}

func NewService(rep *repository.Repository) *Service {
	return &Service{}
}