package pkg

import (
	"time"
)

type Task struct {
	Id			int `json:"id"`
	Title		string `json:"title"`
	Description	string `json:"description"`
	CompletedAt time.Time `json:"completedAt"`
}

type TasksList struct {
	Id			int `json:"id"`
	Title		string `json:"title"`
	Description	string `json:"description"`
}

type TasksListTask struct {
	Id		int 
	ListId	int 
	TaskId	int 
}

type UserListTasks struct {
	Id		int 
	ListId	int 
	UserId	int 
}


