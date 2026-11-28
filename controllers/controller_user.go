package controllers

import (
    "net/http"

    "santrikoding/backend-api/database"
    "santrikoding/backend-api/helpers"
    "santrikoding/backend-api/models"
    "santrikoding/backend-api/structs"

    "github.com/gin-gonic/gin"
)

// FindUsers returns all registered users.
func FindUsers(c *gin.Context) {
    v_users := []models.User{}

    database.DB.Find(&v_users)

    c.JSON(http.StatusOK, structs.SuccessResponse{
        Success: true,
        Message: "Lists Data Users",
        Data:    v_users,
    })
}

// CreateUser adds a new user account.
func CreateUser(c *gin.Context) {
    v_req := structs.UserCreateRequest{}

    if v_err := c.ShouldBindJSON(&v_req); v_err != nil {
        c.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
            Success: false,
            Message: "Validation Errors",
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
        c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
            Success: false,
            Message: "Failed to create user",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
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

// FindUserById returns one user by its ID.
func FindUserById(c *gin.Context) {
    v_id := c.Param("id")
    v_user := models.User{}

    if v_err := database.DB.First(&v_user, v_id).Error; v_err != nil {
        c.JSON(http.StatusNotFound, structs.ErrorResponse{
            Success: false,
            Message: "User not found",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    c.JSON(http.StatusOK, structs.SuccessResponse{
        Success: true,
        Message: "User Found",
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

// UpdateUser changes an existing user.
func UpdateUser(c *gin.Context) {
    v_id := c.Param("id")
    v_user := models.User{}

    if v_err := database.DB.First(&v_user, v_id).Error; v_err != nil {
        c.JSON(http.StatusNotFound, structs.ErrorResponse{
            Success: false,
            Message: "User not found",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    v_req := structs.UserUpdateRequest{}

    if v_err := c.ShouldBindJSON(&v_req); v_err != nil {
        c.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
            Success: false,
            Message: "Validation Errors",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    v_user.Name = v_req.Name
    v_user.Username = v_req.Username
    v_user.Email = v_req.Email
    v_user.Password = helpers.HashPassword(v_req.Password)

    if v_err := database.DB.Save(&v_user).Error; v_err != nil {
        c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
            Success: false,
            Message: "Failed to update user",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    c.JSON(http.StatusOK, structs.SuccessResponse{
        Success: true,
        Message: "User updated successfully",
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

// DeleteUser removes a user from the database.
func DeleteUser(c *gin.Context) {
    v_id := c.Param("id")
    v_user := models.User{}

    if v_err := database.DB.First(&v_user, v_id).Error; v_err != nil {
        c.JSON(http.StatusNotFound, structs.ErrorResponse{
            Success: false,
            Message: "User not found",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    if v_err := database.DB.Delete(&v_user).Error; v_err != nil {
        c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
            Success: false,
            Message: "Failed to delete user",
            Errors:  helpers.TranslateErrorMessage(v_err),
        })
        return
    }

    c.JSON(http.StatusOK, structs.SuccessResponse{
        Success: true,
        Message: "User deleted successfully",
    })
}
