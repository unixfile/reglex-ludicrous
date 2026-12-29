// Package cue has the lexer of chroma's cue as machine code.
package cue

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(62, image)
