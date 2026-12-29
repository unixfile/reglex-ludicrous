// Package luau has the lexer of chroma's luau as machine code.
package luau

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(153, image)
