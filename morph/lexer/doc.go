// Package lexer turns Morph source text into tokens (grammar part B).
//
// Keywords are not decided here: a word is a Name unless it is reserved
// (B.6), and the parser decides from its place whether a Name is a
// contextual keyword.
package lexer

//go:generate go run gen_emoji.go
