package dto

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}
type GetUserInfoByIdRequest struct {
	UserId string `json:"user_id"`
}
type RequestPassworReset struct {
	Email string `json:"email"`
}
type ConfirmPasswordReset struct {
	Token string `json:"token"`
	NewPassword string `json:"new_password"`
}
