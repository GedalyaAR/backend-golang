package helpers

import (
    "fmt"
    "strings"

    "github.com/go-playground/validator/v10"
    "gorm.io/gorm"
)

// TranslateErrorMessage turns validator and GORM errors into field messages.
func TranslateErrorMessage(p_err error) map[string]string {
    v_errors_map := make(map[string]string)

    // Translate validator.v10 field errors.
    if v_validation_errors, v_ok := p_err.(validator.ValidationErrors); v_ok {
        for _, v_field_error := range v_validation_errors {
            v_field := v_field_error.Field()
            switch v_field_error.Tag() {
            case "required":
                v_errors_map[v_field] = fmt.Sprintf("%s is required", v_field)
            case "email":
                v_errors_map[v_field] = "Invalid email format"
            case "unique":
                v_errors_map[v_field] = fmt.Sprintf("%s already exists", v_field)
            case "min":
                v_errors_map[v_field] = fmt.Sprintf("%s must be at least %s characters", v_field, v_field_error.Param())
            case "max":
                v_errors_map[v_field] = fmt.Sprintf("%s must be at most %s characters", v_field, v_field_error.Param())
            case "numeric":
                v_errors_map[v_field] = fmt.Sprintf("%s must be a number", v_field)
            default:
                v_errors_map[v_field] = "Invalid value"
            }
        }
    }

    // Translate duplicate entries and missing records from GORM.
    if p_err != nil {
        if strings.Contains(p_err.Error(), "Duplicate entry") {
            if strings.Contains(p_err.Error(), "username") {
                v_errors_map["Username"] = "Username already exists"
            }
            if strings.Contains(p_err.Error(), "email") {
                v_errors_map["Email"] = "Email already exists"
            }
        } else if p_err == gorm.ErrRecordNotFound {
            v_errors_map["Error"] = "Record not found"
        }
    }

    return v_errors_map
}

// IsDuplicateEntryError reports whether the database error is a duplicate entry.
func IsDuplicateEntryError(p_err error) bool {
    return p_err != nil && strings.Contains(p_err.Error(), "Duplicate entry")
}
