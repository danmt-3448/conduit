package handlers

import (
	"errors"
	"net/http"

	"github.com/danmt-3448/conduit/internal/auth"
	"github.com/danmt-3448/conduit/internal/dto"
	"github.com/danmt-3448/conduit/internal/models"
	"github.com/danmt-3448/conduit/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// RegisterReq is the RealWorld-wrapped body for POST /api/users:
// {"user": {"username": "...", "email": "...", "password": "..."}}.
type RegisterReq struct {
	User struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"user"`
}

// LoginReq is the RealWorld-wrapped body for POST /api/users/login:
// {"user": {"email": "...", "password": "..."}}.
type LoginReq struct {
	User struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"user"`
}

// UpdateReq is the RealWorld-wrapped body for PUT /api/user. Every field is a
// pointer so an absent field (nil) is distinguishable from an empty one — only
// provided fields are applied.
type UpdateReq struct {
	User struct {
		Username *string `json:"username"`
		Email    *string `json:"email"`
		Password *string `json:"password"`
		Bio      *string `json:"bio"`
		Image    *string `json:"image"`
	} `json:"user"`
}

// UserHandler serves user- and profile-related endpoints.
type UserHandler struct {
	users     repository.UserRepository
	jwtSecret []byte
}

// NewUserHandler builds a UserHandler with its repository and JWT secret injected.
func NewUserHandler(users repository.UserRepository, jwtSecret []byte) *UserHandler {
	return &UserHandler{users: users, jwtSecret: jwtSecret}
}

// Register handles POST /api/users. It accepts the RealWorld-wrapped body
// {"user": {username, email, password}}, hashes the password with bcrypt and
// persists the user. Duplicate handling (c) and the 201 token response (d) come
// in later steps.
func (h *UserHandler) Register(c *echo.Context) error {
	var req RegisterReq
	if err := c.Bind(&req); err != nil {
		return err // malformed JSON -> 400
	}

	// Câu (b): the three fields are required. Collect every blank one so the
	// client sees all problems at once, in RealWorld's {"errors": {...}} shape.
	errs := map[string][]string{}
	if req.User.Username == "" {
		errs["username"] = []string{"can't be blank"}
	}
	if req.User.Email == "" {
		errs["email"] = []string{"can't be blank"}
	}
	if req.User.Password == "" {
		errs["password"] = []string{"can't be blank"}
	}
	if len(errs) > 0 {
		return c.JSON(http.StatusUnprocessableEntity, map[string]any{"errors": errs})
	}

	hash, err := auth.HashPassword(req.User.Password)
	if err != nil {
		return err
	}

	u := models.User{
		Username: req.User.Username,
		Email:    req.User.Email,
		Password: hash, // store hash, never plaintext
	}
	if err := h.users.Create(c.Request().Context(), &u); err != nil {
		// Câu (c): the DB's unique index is the authoritative guard against a
		// duplicate email/username; a violation surfaces here as 409.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return emailTaken(c)
		}
		return err
	}

	token, err := auth.GenerateToken(u.ID, h.jwtSecret)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]any{"user": dto.ToUserDTO(u, token)})
}

// emailTaken returns the shared 409 used when a create or update collides with
// the unique index on email/username.
func emailTaken(c *echo.Context) error {
	return c.JSON(http.StatusConflict, map[string]any{
		"errors": map[string][]string{"email": {"has already been taken"}},
	})
}

// Login handles POST /api/users/login. It looks the user up by email, verifies
// the password against the stored bcrypt hash, and returns a fresh token.
//
// A missing user and a wrong password both return the same generic 401 — never
// reveal which one failed, or an attacker can enumerate registered emails.
func (h *UserHandler) Login(c *echo.Context) error {
	var req LoginReq
	if err := c.Bind(&req); err != nil {
		return err // malformed JSON -> 400
	}

	u, err := h.users.FindByEmail(c.Request().Context(), req.User.Email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return invalidCredentials(c)
	}
	if err != nil {
		return err // real DB error -> 500
	}
	if !auth.CheckPassword(u.Password, req.User.Password) {
		return invalidCredentials(c)
	}

	token, err := auth.GenerateToken(u.ID, h.jwtSecret)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{"user": dto.ToUserDTO(*u, token)})
}

// Update handles PUT /api/user. It loads the authenticated user, applies only
// the fields present in the body, re-hashes the password when a new one is
// given, and returns the updated user. A colliding email/username yields 409.
func (h *UserHandler) Update(c *echo.Context) error {
	var req UpdateReq
	if err := c.Bind(&req); err != nil {
		return err // malformed JSON -> 400
	}

	u, err := h.users.FindByID(c.Request().Context(), CurrentUserID(c))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return invalidCredentials(c)
	}
	if err != nil {
		return err
	}

	if req.User.Username != nil {
		u.Username = *req.User.Username
	}
	if req.User.Email != nil {
		u.Email = *req.User.Email
	}
	if req.User.Bio != nil {
		u.Bio = *req.User.Bio
	}
	if req.User.Image != nil {
		u.Image = *req.User.Image
	}
	if req.User.Password != nil {
		hash, err := auth.HashPassword(*req.User.Password)
		if err != nil {
			return err
		}
		u.Password = hash
	}

	if err := h.users.Update(c.Request().Context(), u); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return emailTaken(c)
		}
		return err
	}

	token, err := auth.GenerateToken(u.ID, h.jwtSecret)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{"user": dto.ToUserDTO(*u, token)})
}

// invalidCredentials returns the shared 401 for a failed login, with the generic
// message the RealWorld spec requires.
func invalidCredentials(c *echo.Context) error {
	return c.JSON(http.StatusUnauthorized, map[string]any{
		"errors": map[string][]string{"credentials": {"invalid"}},
	})
}

// CurrentUserID reads the authenticated user's id from the JWT claims the auth
// middleware stored under "user". It returns 0 when the request did not pass the
// middleware (e.g. a public route), using the type-safe echo.ContextGet so a
// missing key yields an error instead of a panic.
func CurrentUserID(c *echo.Context) uint {
	tok, err := echo.ContextGet[*jwt.Token](c, "user")
	if err != nil {
		return 0
	}
	return tok.Claims.(*auth.Claims).UserID
}

// Current handles GET /api/user. It reads the user id from the verified JWT
// claims, loads the user from the DB and returns it with a fresh token. A valid
// token for a since-deleted user yields a 401.
func (h *UserHandler) Current(c *echo.Context) error {
	u, err := h.users.FindByID(c.Request().Context(), CurrentUserID(c))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return invalidCredentials(c)
	}
	if err != nil {
		return err
	}

	token, err := auth.GenerateToken(u.ID, h.jwtSecret)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{"user": dto.ToUserDTO(*u, token)})
}

// GetProfile handles GET /api/profiles/:username and returns
// {"profile": {...}} or 404 when the username does not exist. `following` is
// fixed false until the follow feature exists.
func (h *UserHandler) GetProfile(c *echo.Context) error {
	u, err := h.users.FindByUsername(c.Request().Context(), c.Param("username"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "profile not found")
	}
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{"profile": dto.ToProfileDTO(*u, false)})
}
