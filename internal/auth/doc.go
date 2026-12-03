// Package auth owns accounts and sessions: password hashing, the session
// cookie, registration, login, logout and the middleware that protects routes.
// It never imports the chat package; a callback tells the caller when a
// session ends.
package auth
