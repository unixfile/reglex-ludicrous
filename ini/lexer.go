// Package ini has the lexer of chroma's ini as machine code.
package ini

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(128, image)
