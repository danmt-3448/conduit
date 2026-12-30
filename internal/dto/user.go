package dto

import "github.com/danmt-3448/conduit/internal/models"

// UserDTO is the RealWorld private view of the authenticated user, returned by
// all four User endpoints (register, login, current, update). It carries email
// and token — fields ProfileDTO must never expose — and deliberately omits
// password so the hash never reaches the client.
//
// bio/image are *string so an unset value serializes as JSON null, per spec.
type UserDTO struct {
	Email    string  `json:"email"`
	Token    string  `json:"token"`
	Username string  `json:"username"`
	Bio      *string `json:"bio"`
	Image    *string `json:"image"`
}

// ToUserDTO maps a user model to its private view. The token is passed in by the
// caller because it is minted per-request, not stored on the model.
func ToUserDTO(u models.User, token string) UserDTO {
	return UserDTO{
		Email:    u.Email,
		Token:    token,
		Username: u.Username,
		Bio:      nilIfEmpty(u.Bio),
		Image:    nilIfEmpty(u.Image),
	}
}

// nilIfEmpty returns nil for an empty string so the field serializes as JSON
// null rather than "", matching the RealWorld spec for unset bio/image.
func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
