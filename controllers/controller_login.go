package controllers

import (
    "net/http"

    "santrikoding/backend-api/database"
    "santrikoding/backend-api/helpers"
    "santrikoding/backend-api/models"
    "santrikoding/backend-api/structs"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
)

// Login checks the credentials and returns a token for the user.
func Login(c *gin.Context) {
    v_req := structs.UserLoginRequest{}
    v_user := models.User{}

    if v_err := c.ShouldBindJSON(&v_req); v_err != nil {
        c.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
            Success: false,
            Message: "Validation Errors",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    // Look up the user by username.
    if v_err := database.DB.Where("username = ?", v_req.Username).First(&v_user).Error; v_err != nil {
        c.JSON(http.StatusUnauthorized, structs.ErrorResponse{
            Success: false,
            Message: "User Not Found",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    // Compare the submitted password with the stored hash.
    if v_err := bcrypt.CompareHashAndPassword([]byte(v_user.Password), []byte(v_req.Password)); v_err != nil {
        c.JSON(http.StatusUnauthorized, structs.ErrorResponse{
            Success: false,
            Message: "Invalid Password",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    v_token := helpers.GenerateToken(v_user.Username)

    c.JSON(http.StatusOK, structs.SuccessResponse{
        Success: true,
        Message: "Login Success",
        Data: structs.UserResponse{
            Id:        v_user.Id,
            Name:      v_user.Name,
            Username:  v_user.Username,
            Email:     v_user.Email,
            CreatedAt: v_user.CreatedAt.String(),
            UpdatedAt: v_user.UpdatedAt.String(),
            Token:     &v_token,
        },
    })
}
