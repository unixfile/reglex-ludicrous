// Package arangodb_aql has the lexer of chroma's arangodb_aql as machine code.
package arangodb_aql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(15, image)
