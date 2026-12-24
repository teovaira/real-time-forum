package auth

import (
	"database/sql"
	"net/http"
	"strings"

	"real-time-forum/internal/database"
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

		// Trimmed here, so what is validated is what gets stored. The password
		// stays as typed: a login has to send the same bytes.
		in.Nickname = strings.TrimSpace(in.Nickname)
		in.Email = strings.TrimSpace(in.Email)
		in.FirstName = strings.TrimSpace(in.FirstName)
		in.LastName = strings.TrimSpace(in.LastName)

		if errs := ValidateRegistration(in); len(errs) != 0 {
			httpx.WriteValidationError(w, errs)
			return
		}

		// No look-up before the insert: two requests could both pass it. The
		// UNIQUE constraint is what decides.
		user, err := CreateUser(db, in)
		if database.IsUniqueViolation(err) {
			httpx.WriteError(w, http.StatusConflict, httpx.CodeConflict, "nickname already taken")
			return
		}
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
