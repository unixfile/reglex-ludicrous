// Package genshi_html has the lexer of chroma's genshi_html as machine code.
package genshi_html

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(98, image)
