package structs

// UserResponse carries user data in API responses.
type UserResponse struct {
    Id        uint    `json:"id"`
    Name      string  `json:"name"`
    Username  string  `json:"username"`
    Email     string  `json:"email"`
    CreatedAt string  `json:"created_at"`
    UpdatedAt string  `json:"updated_at"`
    Token     *string `json:"token,omitempty"`
}

// UserCreateRequest carries the data needed to create a user.
type UserCreateRequest struct {
    Name     string `json:"name" binding:"required"`
    Username string `json:"username" binding:"required" gorm:"unique;not null"`
    Email    string `json:"email" binding:"required" gorm:"unique;not null"`
    Password string `json:"password" binding:"required"`
}

// UserUpdateRequest carries the data needed to update a user.
type UserUpdateRequest struct {
    Name     string `json:"name" binding:"required"`
    Username string `json:"username" binding:"required" gorm:"unique;not null"`
    Email    string `json:"email" binding:"required" gorm:"unique;not null"`
    Password string `json:"password,omitempty"`
}

// UserLoginRequest carries the credentials used to log in.
type UserLoginRequest struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}
