package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.com/amankhys/shop2/common/constants"
)

type Claims struct {
	UserID int    `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// AuthMiddleware validates the JWT token and, optionally, enforces that the
// authenticated user has one of the required roles.
//
// Usage:
//   // Any authenticated user
//   r.Handle("/profile", AuthMiddleware(secret)(profileHandler))
//
//   // Only admin users
//   r.Handle("/admin", AuthMiddleware(secret, "admin")(adminHandler))
//
// If one or more roles are provided, the middleware will return 403 Forbidden
// when the user's role from the token does not match any of the required roles.
func AuthMiddleware(secret []byte, requiredRoles ...string) func(http.HandlerFunc) http.Handler {
	return func(next http.HandlerFunc) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "missing token", http.StatusUnauthorized)
				// removed becasue we don't want the request to move forward
				// without the token
				// next.ServeHTTP(w, r)
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

			claims := &Claims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
				return secret, nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			// If this middleware was configured with requiredRoles, ensure
			// that the user's role from the token is allowed.
			if len(requiredRoles) > 0 {
				roleAllowed := false
				for _, role := range requiredRoles {
					if claims.Role == role {
						roleAllowed = true
						break
					}
				}

				if !roleAllowed {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			}

			// attach user info to context
			ctx := context.WithValue(r.Context(), constants.UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, constants.RoleKey, constants.ContextKey(claims.Role))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
