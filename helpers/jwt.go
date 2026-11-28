package helpers

import (
    "time"

    "santrikoding/backend-api/config"

    "github.com/golang-jwt/jwt/v5"
)

// v_jwt_key is the token secret, falling back to "secret_key" when JWT_SECRET is unset.
var v_jwt_key = []byte(config.GetEnv("JWT_SECRET", "secret_key"))

// GenerateToken signs a token for the username that expires in 60 minutes.
func GenerateToken(p_username string) string {
    // Set the expiry time to 60 minutes from now.
    v_expiration_time := time.Now().Add(60 * time.Minute)

    // Put the username in "sub" and the expiry in "exp".
    v_claims := &jwt.RegisteredClaims{
        Subject:   p_username,
        ExpiresAt: jwt.NewNumericDate(v_expiration_time),
    }

    // Sign the token with HS256.
    // shortcut: signing errors are ignored, return (string, error) when signing failure must be handled
    v_token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, v_claims).SignedString(v_jwt_key)

    return v_token
}
