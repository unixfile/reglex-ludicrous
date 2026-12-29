// Package jq has the lexer of chroma's jq as machine code.
package jq

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(136, image)
