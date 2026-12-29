// Package bash has the lexer of chroma's bash as machine code.
package bash

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(25, image)
