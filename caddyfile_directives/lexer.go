// Package caddyfile_directives has the lexer of chroma's caddyfile_directives as machine code.
package caddyfile_directives

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(42, image)
