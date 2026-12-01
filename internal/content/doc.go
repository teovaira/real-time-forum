// Package content owns the forum's posts, categories, comments and reactions:
// the queries that store them and the JSON routes that serve them. Handlers
// never write SQL; they call the query functions.
package content
