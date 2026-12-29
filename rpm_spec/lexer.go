// Package rpm_spec has the lexer of chroma's rpm_spec as machine code.
package rpm_spec

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(237, image)
