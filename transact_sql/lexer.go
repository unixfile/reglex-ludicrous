// Package transact_sql has the lexer of chroma's transact_sql as machine code.
package transact_sql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(285, image)
