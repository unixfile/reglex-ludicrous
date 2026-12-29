// Package onesenterprise has the lexer of chroma's onesenterprise as machine code.
package onesenterprise

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(192, image)
