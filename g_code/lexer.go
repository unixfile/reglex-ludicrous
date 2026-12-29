// Package g_code has the lexer of chroma's g_code as machine code.
package g_code

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(90, image)
