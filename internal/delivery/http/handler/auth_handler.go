package handler

import (
	"golang-rest-api/internal/entity"
	"golang-rest-api/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	a usecase.AuthUsecase
}

func NewAuthHandler(r *gin.Engine, a usecase.AuthUsecase) {
	h := &AuthHandler{a}
	r.POST("/register", h.Register)

}

// Register User
func (h *AuthHandler) Register(c *gin.Context) {
	var params entity.RegisterParams
	err := c.ShouldBindJSON(&params)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.a.Register(params.Email, params.Username, params.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "user registered successfully"})
}
