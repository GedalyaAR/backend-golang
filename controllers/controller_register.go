package controllers

import (
    "net/http"

    "santrikoding/backend-api/database"
    "santrikoding/backend-api/helpers"
    "santrikoding/backend-api/models"
    "santrikoding/backend-api/structs"

    "github.com/gin-gonic/gin"
)

// Register creates a new user account.
func Register(c *gin.Context) {
    v_req := structs.UserCreateRequest{}

    if v_err := c.ShouldBindJSON(&v_req); v_err != nil {
        c.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
            Success: false,
            Message: "Validasi Errors",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    v_user := models.User{
        Name:     v_req.Name,
        Username: v_req.Username,
        Email:    v_req.Email,
        Password: helpers.HashPassword(v_req.Password),
    }

    if v_err := database.DB.Create(&v_user).Error; v_err != nil {
        if helpers.IsDuplicateEntryError(v_err) {
            c.JSON(http.StatusConflict, structs.ErrorResponse{
                Success: false,
                Message: "Duplicate entry error",
                Errors:  helpers.TranslateErrorMessage(v_err),
            })
        } else {
            c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
                Success: false,
                Message: "Failed to create user",
                Errors:  helpers.TranslateErrorMessage(v_err),
            })
        }
        return
    }

    c.JSON(http.StatusCreated, structs.SuccessResponse{
        Success: true,
        Message: "User created successfully",
        Data: structs.UserResponse{
            Id:        v_user.Id,
            Name:      v_user.Name,
            Username:  v_user.Username,
            Email:     v_user.Email,
            CreatedAt: v_user.CreatedAt.Format("2006-01-02 15:04:05"),
            UpdatedAt: v_user.UpdatedAt.Format("2006-01-02 15:04:05"),
        },
    })
}
