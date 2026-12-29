// Package yaml_jinja has the lexer of chroma's yaml_jinja as machine code.
package yaml_jinja

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(316, image)
