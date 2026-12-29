// Package php has the lexer of chroma's php as machine code.
package php

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(198, image)
