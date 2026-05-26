package fuego

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrUnauthorized is used for authorization errors
	//
	// Deprecated: Use [UnauthorizedError] instead.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrTokenNotFound is used when the token is not found
	//
	// Deprecated: Use [UnauthorizedError] instead.
	ErrTokenNotFound = errors.New("token not found")
	// ErrInvalidTokenType is used when the token type is invalid
	//
	// Deprecated: Use [UnauthorizedError] instead.
	ErrInvalidTokenType = errors.New("invalid token type")
	// ErrInvalidRolesType is used when the roles type is invalid
	//
	// Deprecated: Use [UnauthorizedError] instead.
	ErrInvalidRolesType = errors.New("invalid role type. Must be []string")
	// ErrExpired is used when the token is expired
	//
	// Deprecated: Use [ForbiddenError] instead.
	ErrExpired = errors.New("token is expired")
)

// Security holds the key to sign the JWT tokens, and configuration information.
// The key isn't accessible once created to avoid leaking it.
// To use it, please use the methods provided.
type Security struct {
	key             *ecdsa.PrivateKey
	Now             func() time.Time
	ExpiresInterval time.Duration
}

func NewSecurity() Security { _ = "STUB: not implemented"; return *new(Security) }

// GenerateToken generates a JWT token with the given claims.
// The claims must be a jwt.MapClaims or embed jwt.RegisteredClaims.
func (security Security) GenerateToken(claims jwt.Claims) (token string, err error) {
	_ = "STUB: not implemented"
	return "", nil
}

// GenerateTokenToCookies generates a JWT token with the given claims and writes it to the cookies.
func (security Security) GenerateTokenToCookies(claims jwt.Claims, w http.ResponseWriter) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// SameSite: http.SameSiteStrictMode,
// Secure:   true,

func (security Security) ValidateToken(token string) (*jwt.Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type AutoAuthConfig struct {
	VerifyUserInfo func(user, password string) (jwt.Claims, error) // Must check the username and password, and return the claims
	Enabled        bool
}

type contextKey string

const (
	contextKeyJWT contextKey = "jwtInfo"
)

func WithValue(ctx context.Context, val any) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// TokenFromContext returns the validated token from the context, if found.
// To check if the user is authorized, use the [AuthWall] middleware, or create your own middleware.
// Even though it returns a jwt.MapClaims, the real underlying type is the one you chose when calling [Security.GenerateToken].
// Example:
//
//	token, err := fuego.TokenFromContext[MyCustomTokenType](ctx.Context())
func TokenFromContext(ctx context.Context) (jwt.Claims, error) {
	_ = "STUB: not implemented"
	return *new(jwt.Claims), nil
}

// GetToken returns the validated token from the context, if found.
// To check if the user is authorized, use the [AuthWall] middleware, or create your own middleware.
// Example:
//
//	token, err := fuego.GetToken[MyCustomTokenType](ctx.Context())
func GetToken[T any](ctx context.Context) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func TokenFromHeader(r *http.Request) string {
	_ = "STUB: not implemented"
	// Get the authorizationHeader from the header
	return ""
}

// Removes "Bearer " from the header

const JWTCookieName = "jwt_token"

func TokenFromCookie(r *http.Request) string { _ = "STUB: not implemented"; return "" }

func TokenFromQueryParam(r *http.Request) string { _ = "STUB: not implemented"; return "" }

// TokenToContext is a middleware that checks if the user is authenticated from various authentication methods.
// Once found, the token is parsed, validated and the claims are set in the context.
// TLDR: after this middleware, the token is either non-existent or validated.
// You can use [TokenFromContext] to get the claims
func (security Security) TokenToContext(searchFunc ...func(*http.Request) string) func(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return nil
}

// Get the authorizationHeader from the header

// Unauthenticated, might be legit

// Validate the token

// Get the claims

// Set the subject and roles in the context

// Call the next handler

func checkRolesOr(acceptedRoles ...string) func(userRoles ...string) bool {
	_ = "STUB: not implemented"
	return nil
}

func checkRolesRegex(acceptedRolesRegex *regexp.Regexp) func(userRoles ...string) bool {
	_ = "STUB: not implemented"
	return nil
}

// AuthWall is a middleware that checks if the user is authorized.
// If not, it returns an error.
// If authorized roles are provided, the user must have at least one of its role in the list.
// For example:
//
//	AuthWall("admin", "chef") // Will block a user with the "waiter" role and allow a user with a role "chef".
//	AuthWall("chef") // Will block a user with the "admin" and "client" role.
//	AuthWall() // Will block all users. To simply Check if the user is authenticated, use the [TokenToContext] middleware.
//
// See the tests for more examples.
func AuthWall(authorizedRoles ...string) func(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return nil
}

// AuthWallRegexp is a middleware that checks if the user is authorized.
// If not, it returns an error.
// If authorized roles are provided, the user must have at least one of its role in the list that matches the regex.
// For example:
//
//	myRegexRule := regexp.MustCompile(`^(super)?admin$`)
//	AuthWallRegex(myRegexRule) // Will block a user with the "waiter" role and allow a user with a role "admin".
//
// See the tests for more examples.
func AuthWallRegexp(acceptedRolesRegex *regexp.Regexp) func(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return nil
}

// AuthWallRegex is a middleware that checks if the user is authorized.
// If not, it returns an error.
// If authorized roles are provided, the user must have at least one of its role in the list that matches the regex.
// For example:
//
//	AuthWallRegex(`^(super)?admin$`) // Will block a user with the "waiter" role and allow a user with a role "admin".
//
// See the tests for more examples.
func AuthWallRegex(acceptedRolesRegex string) func(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return nil
}

// AuthWall is a middleware that checks if the user is authorized.
// It takes a function that checks if the user is authorized.
func authWall(authorizeFunc func(userRoles ...string) bool) func(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return nil
}

// Get the authorizationHeader from the context (set by TokenToContext)

// Get the subject and userRoles from the claims

// Check if the user is authorized

// Call the next handler

type tokenResponse struct {
	Token string `json:"token"`
}

// StdLoginHandler is a premade login handler.
// It takes a function that checks if the user is authorized.
// Example:
//
//	security := fuego.NewSecurity()
//	security.ExpiresInterval = 24 * time.Hour
//	fuego.Post(s, "/login", security.StdLoginHandler(verifyUserInfo))
//	...
//	func verifyUserInfo(r *http.Request) (jwt.Claims, error) {
//		// Get the username and password from the request
//		username := r.FormValue("username")
//		password := r.FormValue("password")
//		// ...
//		// Check if the username and password are correct.
//		// Usually, you would check in a database.
//		if username != "myUsername" || password != "myPassword" {
//			return nil, errors.New("invalid username or password")
//		}
//		// ...
//		// Return the claims
//		return &MyCustomToken{
//			It is recommended to embed jwt.RegisteredClaims in your custom struct that will define your JWT.
//			RegisteredClaims: jwt.RegisteredClaims{
//				Issuer:    username,
//				Subject:   username,
//				Audience:  jwt.ClaimStrings{"aud1", "aud2"},
//				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
//				IssuedAt:  jwt.NewNumericDate(time.Now()),
//				ID:        "1234567890",
//			},
//			Username: "myUsername",
//		}, nil
func (security Security) StdLoginHandler(verifyUserInfo func(r *http.Request) (jwt.Claims, error)) func(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return nil
}

// Send the token to the cookies

// Send the token to the response
// no need to check err as SendJSON
// responds with a 500 on error to the client

type LoginPayload struct {
	User     string `json:"user" validate:"required"` // Might be an email, a username, or anything else that identifies uniquely the user
	Password string `json:"password" validate:"required"`
}

// LoginHandler is a premade login handler.
// It takes a function that checks if the user is authorized.
// Example:
//
//	security := fuego.NewSecurity()
//	security.ExpiresInterval = 24 * time.Hour
//	fuego.Post(s, "/login", security.LoginHandler(verifyUserInfo))
//	...
//	func verifyUserInfo(r *http.Request) (jwt.Claims, error) {
//		// Get the username and password from the request
//		username := r.FormValue("username")
//		password := r.FormValue("password")
//		// ...
//		// Check if the username and password are correct.
//		// Usually, you would check in a database.
//		if username != "myUsername" || password != "myPassword" {
//			return nil, errors.New("invalid username or password")
//		}
//		// ...
//		// Return the claims
//		return &MyCustomToken{
//			It is recommended to embed jwt.RegisteredClaims in your custom struct that will define your JWT.
//			RegisteredClaims: jwt.RegisteredClaims{
//				Issuer:    username,
//				Subject:   username,
//				Audience:  jwt.ClaimStrings{"aud1", "aud2"},
//				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
//				IssuedAt:  jwt.NewNumericDate(time.Now()),
//				ID:        "1234567890",
//			},
//			Username: "myUsername",
//		}, nil
func (security Security) LoginHandler(verifyUserInfo func(user, password string) (jwt.Claims, error)) func(ContextWithBody[LoginPayload]) (tokenResponse, error) {
	_ = "STUB: not implemented"
	return nil
}

// Send the token to the cookies

// Send the token to the response

// RefreshHandler is a premade refresh handler.
// It refreshes the token with the same information as the previous one, but with a new issued date.
// It sends the new token to the cookies and to the response.
// Usage:
//
//	fuego.PostStd(s, "/auth/refresh", security.RefreshHandler)
func (security Security) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// Send the token to the cookies

// Send the token to the response
// no need to check err as SendJSON
// responds with a 500 on error to the client

// CookieLogoutHandler generates a JWT token with the given claims and writes it to the cookies.
// Usage:
//
//	fuego.PostStd(s, "/auth/logout", security.CookieLogoutHandler)
//
// Dependency to [Security] is for symmetry with [RefreshHandler].
func (security Security) CookieLogoutHandler(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}
