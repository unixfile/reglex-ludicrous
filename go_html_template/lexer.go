// Package go_html_template has the lexer of chroma's go_html_template as machine code.
package go_html_template

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(107, image)
