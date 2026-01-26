package dto
type UserRegisteredParams struct {
    UserID   string `json:"user_id"`
    Email    string `json:"email"`
    FullName string `json:"full_name"`
}
