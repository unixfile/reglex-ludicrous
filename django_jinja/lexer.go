// Package django_jinja has the lexer of chroma's django_jinja as machine code.
package django_jinja

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(71, image)
