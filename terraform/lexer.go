// Package terraform has the lexer of chroma's terraform as machine code.
package terraform

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(278, image)
