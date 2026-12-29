// Package sourcepawn has the lexer of chroma's sourcepawn as machine code.
package sourcepawn

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(257, image)
