// Package fortranfixed has the lexer of chroma's fortranfixed as machine code.
package fortranfixed

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(88, image)
