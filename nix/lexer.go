// Package nix has the lexer of chroma's nix as machine code.
package nix

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(184, image)
