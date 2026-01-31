package pkg

import (
	// "github.com/google/uuid"
)

type User struct {
	ID			int	`json:"-"`
	Username	string	`json:"username" binding:"required"`
	Email		string	`json:"email" binding:"required"`
	Password	string `json:"password" binding:"required"`
}

