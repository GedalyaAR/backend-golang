package structs

// SuccessResponse is the JSON envelope for successful requests.
type SuccessResponse struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    Data    any    `json:"data"`
}
