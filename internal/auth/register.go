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

		user, err := CreateUser(db, in)
		if err != nil {
			httpx.WriteInternal(w, err, "auth: creating the user")
			return
		}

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
