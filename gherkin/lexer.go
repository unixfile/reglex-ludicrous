// Package gherkin has the lexer of chroma's gherkin as machine code.
package gherkin

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(101, image)
