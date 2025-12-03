package constants

type ContextKey string

var (
	// request context and query keys
	UserIDKey ContextKey = "userId"
	RoleKey   ContextKey = "role"
	RoleAdmin ContextKey = "admin"
	RoleUser  ContextKey = "user"

	// authentication key
	AuthSecret = "JWT_SECRET"
)
