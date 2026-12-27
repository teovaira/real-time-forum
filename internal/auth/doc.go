// Package auth owns accounts and sessions: password hashing, the session
// cookie, registration, login, logout and the middleware that protects routes.
// It never imports the chat package; a callback tells the caller about a logout
// of a valid session and about every successful login request.
package auth
