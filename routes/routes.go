package routes

import (
    "santrikoding/backend-api/controllers"
    "santrikoding/backend-api/middlewares"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
)

// SetupRouter builds the HTTP router with all registered routes.
func SetupRouter() *gin.Engine {
    v_router := gin.Default()

    v_router.Use(cors.New(cors.Config{
        AllowOrigins:  []string{"*"},
        AllowMethods:  []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:  []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders: []string{"Content-Length"},
    }))

    v_router.POST("/api/register", controllers.Register)
    v_router.POST("/api/login", controllers.Login)
    v_router.GET("/api/users", middlewares.AuthMiddleware(), controllers.FindUsers)
    v_router.POST("/api/users", middlewares.AuthMiddleware(), controllers.CreateUser)
    v_router.GET("/api/users/:id", middlewares.AuthMiddleware(), controllers.FindUserById)
    v_router.PUT("/api/users/:id", middlewares.AuthMiddleware(), controllers.UpdateUser)
    v_router.DELETE("/api/users/:id", middlewares.AuthMiddleware(), controllers.DeleteUser)

    return v_router
}
