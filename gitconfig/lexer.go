// Package gitconfig has the lexer of chroma's gitconfig as machine code.
package gitconfig

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(102, image)
