// Package pl_pgsql has the lexer of chroma's pl_pgsql as machine code.
package pl_pgsql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(203, image)
