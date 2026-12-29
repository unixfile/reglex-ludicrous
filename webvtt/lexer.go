// Package webvtt has the lexer of chroma's webvtt as machine code.
package webvtt

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(311, image)
