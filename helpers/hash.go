package helpers

import "golang.org/x/crypto/bcrypt"

// HashPassword returns the bcrypt hash of a password.
func HashPassword(p_password string) string {
    // shortcut: bcrypt errors are ignored, return (string, error) when password length must be validated
    v_hashed, _ := bcrypt.GenerateFromPassword([]byte(p_password), bcrypt.DefaultCost)
    return string(v_hashed)
}
