package structs

// ErrorResponse is the JSON envelope for failed requests.
type ErrorResponse struct {
    Success bool              `json:"success"`
    Message string            `json:"message"`
    Errors  map[string]string `json:"errors"`
}
