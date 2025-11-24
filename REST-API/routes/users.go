package routes

import (
	"net/http"

	"example.com/rest-api/models"
	"example.com/rest-api/utils"
	"github.com/gin-gonic/gin"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = user.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not save user to database"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "user signed up successfully", "user": user})
}
func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = user.ValidateCredentials()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	token, err := utils.GenerateToken(user.Email, int64(user.ID))
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate token"})
		return
	}
	context.Header("Authorization", "Bearer "+token)
	context.JSON(http.StatusOK, gin.H{"message": "user logged in successfully"})

}
