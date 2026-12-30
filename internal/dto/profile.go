package dto

import "github.com/danmt-3448/conduit/internal/models"

// ProfileDTO is the RealWorld public view of a user. It deliberately omits
// password and email so those never reach the client.
type ProfileDTO struct {
	Username  string `json:"username"`
	Bio       string `json:"bio"`
	Image     string `json:"image"`
	Following bool   `json:"following"`
}

// ToProfileDTO maps a user model to its public profile view. `following` is a
// computed field (does the current viewer follow this user) — fixed false
// until the follow feature exists.
func ToProfileDTO(u models.User, following bool) ProfileDTO {
	return ProfileDTO{
		Username:  u.Username,
		Bio:       u.Bio,
		Image:     u.Image,
		Following: following,
	}
}
