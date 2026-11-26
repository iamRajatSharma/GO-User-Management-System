package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iamrajatsharma/user-crud-app/models"
	"github.com/iamrajatsharma/user-crud-app/services"
)

type UserHandler struct {
	UserService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		UserService: userService,
	}
}

func (userhandler *UserHandler) GetAllUsers(ctx *gin.Context) {
	users, err := userhandler.UserService.GetAllUsers()

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"messsage": "Failed to fetch users",
			"error":    true,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"messsage": "User fetched successfully",
		"error":    false,
		"users":    users,
	})
}

func (userHandler *UserHandler) GetUserById(ctx *gin.Context) {
	id := ctx.Param("id")
	user, err := userHandler.UserService.GetUserById(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"messsage": "Failed to fetch users",
			"error":    true,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"messsage": "User fetched successfully",
		"error":    false,
		"users":    user,
	})

}

func (userHandler *UserHandler) UpdateUser(ctx *gin.Context) {
	id := ctx.Param("id")
	var req models.UpdateUser

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"messsage": "Failed to Bind user",
			"error":    true,
		})
		return
	}

	user := models.UpdateUser{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	users, err := userHandler.UserService.UpdateUser(user, id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"messsage": "Failed to fetch users",
			"error":    true,
		})
		return
	}

	ctx.JSON(http.StatusBadRequest, gin.H{
		"messsage": "User Updated successfully",
		"error":    false,
		"user":     users,
	})
}

func (userHandler *UserHandler) DeleteUser(ctx *gin.Context) {
	id := ctx.Param("id")
	msg, err := userHandler.UserService.DeleteUser(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": err,
		})
		return
	}

	ctx.JSON(http.StatusBadRequest, gin.H{
		"message": msg,
	})

}

func (userHandler *UserHandler) AddUser(ctx *gin.Context) {
	var req models.UpdateUser

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message":  "err",
			"message2": err,
		})
		return
	}

	user := models.UpdateUser{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	resp, err := userHandler.UserService.AddUser(user)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": err,
		})
		return
	}

	ctx.JSON(http.StatusBadRequest, gin.H{
		"message": resp,
	})
}
