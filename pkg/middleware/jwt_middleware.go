package middleware

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func RequireJWT(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing authorization header")
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Verify signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "invalid token signing method")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil {
			switch {
			case errors.Is(err, jwt.ErrTokenMalformed):
				return fiber.NewError(fiber.StatusUnauthorized, "malformed token")
			case errors.Is(err, jwt.ErrTokenSignatureInvalid):
				return fiber.NewError(fiber.StatusUnauthorized, "invalid token signature")
			case errors.Is(err, jwt.ErrTokenExpired):
				return fiber.NewError(fiber.StatusUnauthorized, "token has expired")
			case errors.Is(err, jwt.ErrTokenNotValidYet):
				return fiber.NewError(fiber.StatusUnauthorized, "token not valid yet")
			default:
				return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
			}
		}

		if !token.Valid {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
		}

		// Store token claims in context for later use
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Locals("claims", claims)
		}

		return c.Next()
	}
}
