// Package caddyfile has the lexer of chroma's caddyfile as machine code.
package caddyfile

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(41, image)
