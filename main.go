package main

import (
    "santrikoding/backend-api/config"
    "santrikoding/backend-api/database"
    "santrikoding/backend-api/routes"
)

func main() {
    // Load values from the .env file.
    config.LoadEnv()

    // Connect to the database and migrate the models.
    database.InitDB()

    // Build the HTTP router.
    v_router := routes.SetupRouter()

    // Start the server on the port from APP_PORT.
    v_router.Run(":" + config.GetEnv("APP_PORT", "3000"))
}
