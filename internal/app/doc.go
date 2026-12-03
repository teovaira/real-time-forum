// Package app builds the server's single HTTP handler. It is the only package
// that imports auth, content, chat and httpx together, so none of them depends
// on how they are put together.
package app
