// Package crlf has CRLF line endings, which the parser takes out of raw string literals and block comments.
package crlf

const raw = `Firstname Lastname
Title
firstname.lastname@company.se` // want `email address in string literal`

/*
Support line:
070-1740604 */ // want `Swedish phone number in comment`
