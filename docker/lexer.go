// Package docker has the lexer of chroma's docker as machine code.
package docker

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(73, image)
