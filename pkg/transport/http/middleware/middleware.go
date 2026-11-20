package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/dockloud/user-auth/pkg/infrastructure/verifier"
)

type contextKey struct{}

func isPublicRoute(r *http.Request, routes []string) bool {
	if slices.Contains(routes, r.URL.Path) ||
		slices.ContainsFunc(
			routes,
			func(s string) bool { return strings.HasPrefix(r.URL.Path, s) }) {
		return true
	}
	return false
}

func UserAuthMiddleware(verifier *verifier.Verifier, publicRoutes ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublicRoute(r, publicRoutes) {
				next.ServeHTTP(w, r)
				return
			}

			header := r.Header.Get("Authorization")
			parts := strings.Fields(header) // ["Bearer", "auth_token_here"]

			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Unaithorized", http.StatusUnauthorized)
				return
			}

			uid, err := verifier.Verify(parts[1])
			if err != nil {
				http.Error(w, "Unaithorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				contextKey{},
				uid,
			)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UIDFromContext(ctx context.Context) (string, bool) {
	uid, ok := ctx.Value(contextKey{}).(string)
	return uid, ok
}
