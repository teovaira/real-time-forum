// Package clock is the single source of the forum's timestamps. Every time
// written to the database or sent to a client goes through it, so they all
// share one format and one time zone.
package clock
