package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

// Claims is the JWT payload stored in every token.
type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Config holds the JWT signing secret and expiry.
type Config struct {
	Secret     []byte
	Expiration time.Duration
}

// NewConfig creates a Config with sensible defaults.
func NewConfig(secret string) Config {
	return Config{
		Secret:     []byte(secret),
		Expiration: 24 * time.Hour,
	}
}

// GenerateToken mints a signed JWT for the given user.
func (c Config) GenerateToken(userID, role string) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(c.Expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(c.Secret)
}

// ParseToken validates and parses a raw JWT string.
func (c Config) ParseToken(raw string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(raw, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return c.Secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// Middleware returns an Echo middleware that validates the Bearer JWT.
func (c Config) Middleware() echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		NewClaimsFunc: func(e echo.Context) jwt.Claims { return new(Claims) },
		SigningKey:     c.Secret,
	})
}

// RequireRole returns an Echo middleware that enforces a minimum role.
// Roles are ordered: admin > editor > viewer.
func RequireRole(role string) echo.MiddlewareFunc {
	order := map[string]int{"viewer": 1, "editor": 2, "admin": 3}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := ClaimsFrom(c)
			if claims == nil {
				return echo.ErrUnauthorized
			}
			if order[claims.Role] < order[role] {
				return echo.ErrForbidden
			}
			return next(c)
		}
	}
}

// ClaimsFrom extracts Claims from an authenticated Echo context.
func ClaimsFrom(c echo.Context) *Claims {
	token, ok := c.Get("user").(*jwt.Token)
	if !ok || token == nil {
		return nil
	}
	claims, _ := token.Claims.(*Claims)
	return claims
}
