package controller

import (
	"github.com/golang-jwt/jwt/v5"

	"github.com/go-fuego/fuego"
)

// MyCustomToken is a custom token that contains the standard claims and some custom claims.
type MyCustomToken struct {
	jwt.RegisteredClaims // Required, this struct contains the standard claims
	Username             string
	UserID               string
	Roles                []string
}

var _ jwt.Claims = &MyCustomToken{}

type LoginPayload struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

// Custom login controller
func (rs Resource) login(c fuego.ContextWithBody[LoginPayload]) (TokenResponse, error) {
	_ = "STUB: not implemented"
	return *new(TokenResponse), nil
}

// Check credentials.
// In a real application, you should check the credentials against a database.

func LoginFunc(user, password string) (jwt.Claims, error) {
	_ = "STUB: not implemented"
	// Check credentials.
	// In a real application, you should check the credentials against a database.
	return *new(jwt.Claims), nil
}
