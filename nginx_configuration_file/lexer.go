// Package nginx_configuration_file has the lexer of chroma's nginx_configuration_file as machine code.
package nginx_configuration_file

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(182, image)
