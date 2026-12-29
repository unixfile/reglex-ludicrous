// Package openedge_abl has the lexer of chroma's openedge_abl as machine code.
package openedge_abl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(193, image)
