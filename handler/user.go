package handler

import (
	"be-adstartup/helper"
	"be-adstartup/user"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	userService user.Service
}

func NewUserHandler(userService user.Service) *userHandler {
	return &userHandler{userService}
}

func (h *userHandler) RegisterUser(c *gin.Context) {
	var input user.RegisterUserInput

	err := c.ShouldBindJSON(&input)
	if err != nil {
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}

		response := helper.APIResponse("Register account failed", http.StatusUnprocessableEntity, "error", errorMessage)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	newUser, err := h.userService.RegisterUser(input)
	if err != nil {
		response := helper.APIResponse("Register account failed", http.StatusBadRequest, "error", nil)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	formatter := user.FormatUser(newUser, "jwttoken")

	response := helper.APIResponse("Account has been registered", http.StatusOK, "success", formatter)

	c.JSON(http.StatusOK, response)
}

func (h *userHandler) Login(c *gin.Context) {
	var input user.LoginInput

	err := c.ShouldBindJSON(&input)
	if err != nil {
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}

		response := helper.APIResponse("Login failed", http.StatusUnprocessableEntity, "error", errorMessage)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	loggedInUser, err := h.userService.Login(input)
	if err != nil {
		// Never expose err.Error(): it must not reveal whether the email
		// exists. The real cause is already logged server-side in service.
		if errors.Is(err, user.ErrInvalidCredentials) {
			errorMessage := gin.H{"errors": user.ErrInvalidCredentials.Error()}
			response := helper.APIResponse("Login failed", http.StatusUnauthorized, "error", errorMessage)
			c.JSON(http.StatusUnauthorized, response)
			return
		}
		errorMessage := gin.H{"errors": "internal server error"}
		response := helper.APIResponse("Login failed", http.StatusInternalServerError, "error", errorMessage)
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	formatter := user.FormatUser(loggedInUser, "jwttoken")

	response := helper.APIResponse("Login Success", http.StatusOK, "success", formatter)

	c.JSON(http.StatusOK, response)

}

func (h *userHandler) CheckEmailAvailability(c *gin.Context) {
	var input user.CheckEmailInput

	err := c.ShouldBindJSON(&input)
	if err != nil {
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}

		response := helper.APIResponse("Check email availability failed", http.StatusUnprocessableEntity, "error", errorMessage)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	IsEmailAvailable, err := h.userService.IsEmailAvailability(input)
	if err != nil {
		// Never expose err.Error(): it must not reveal whether the email
		// exists. The real cause is already logged server-side in service.
		if errors.Is(err, user.ErrInvalidCredentials) {
			errorMessage := gin.H{"errors": user.ErrInvalidCredentials.Error()}
			response := helper.APIResponse("Check email availability failed", http.StatusUnauthorized, "error", errorMessage)
			c.JSON(http.StatusUnauthorized, response)
			return
		}
		errorMessage := gin.H{"errors": "internal server error"}
		response := helper.APIResponse("Check email availability failed", http.StatusInternalServerError, "error", errorMessage)
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	data := gin.H{
		"is_available": IsEmailAvailable,
	}

	metaMessage := "Email has been registered"
	if IsEmailAvailable {
		metaMessage = "Email is available"
	}

	response := helper.APIResponse(metaMessage, http.StatusOK, "success", data)

	c.JSON(http.StatusOK, response)
}
