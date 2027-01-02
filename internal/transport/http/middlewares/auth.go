package middlewares

import (
	"errors"
	"net/http"

	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/sirupsen/logrus"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

// RequireOrderStaff allows the Admin and Fulfillment roles.
func RequireOrderStaff(userRepo *repositories.UserReadRepository) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessionContainer := session.GetSessionFromRequestContext(r.Context())
			if sessionContainer == nil {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}

			user, err := userRepo.FindBySuperTokensUserID(
				r.Context(),
				sessionContainer.GetUserID(),
			)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				http.Error(w, "User not found", http.StatusForbidden)
				return
			}
			if err != nil {
				logrus.WithError(err).Error("Failed to load the authenticated user")
				http.Error(w, "Unable to load user", http.StatusInternalServerError)
				return
			}
			if !user.RoleID.IsOrderStaff() {
				http.Error(w, "Administrator or fulfillment access required", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// AuthMiddleware validates the SuperTokens session and adds it to the request context.
func AuthMiddleware(next http.Handler) http.Handler {
	return session.VerifySession(nil, next.ServeHTTP)
}
