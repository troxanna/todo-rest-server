package handler

import (
	// "fmt"

	"github.com/gin-gonic/gin"
	repository "github.com/troxanna/todo-rest-server/pkg/repository"
)

func (h *Handler) createList(c *gin.Context) {

}

func (h *Handler) getLists(c *gin.Context) {
	// fmt.Println("getLists")
	repository.GetListsFromDB()
}

func (h *Handler) getListById(c *gin.Context) {
	
}

func (h *Handler) updateList(c *gin.Context) {
	
}

func (h *Handler) deleteList(c *gin.Context) {
	
}