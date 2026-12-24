package auth

import (
	"database/sql"
	"net/http"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
)

// RegisterHandler creates an account and logs it in, so a new user does not
// have to enter the same credentials twice.
func RegisterHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in RegisterInput
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}

		if errs := ValidateRegistration(in); len(errs) != 0 {
			httpx.WriteValidationError(w, errs)
			return
		}

		user, err := CreateUser(db, in)
		if err != nil {
			httpx.WriteInternal(w, err, "auth: creating the user")
			return
		}

		token, expiresAt, err := CreateSession(db, user.ID)
		if err != nil {
			httpx.WriteInternal(w, err, "auth: starting the new user's session")
			return
		}
		// Before WriteJSON: headers set after the status is sent are lost.
		setSessionCookie(w, token, expiresAt)

		httpx.WriteJSON(w, http.StatusCreated, models.SelfUser{
			ID:        user.ID,
			Nickname:  user.Nickname,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Age:       user.Age,
			Gender:    user.Gender,
		})
	}
}
