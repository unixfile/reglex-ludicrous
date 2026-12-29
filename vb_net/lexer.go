// Package vb_net has the lexer of chroma's vb_net as machine code.
package vb_net

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(301, image)
