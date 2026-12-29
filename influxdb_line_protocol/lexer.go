// Package influxdb_line_protocol has the lexer of chroma's influxdb_line_protocol as machine code.
package influxdb_line_protocol

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(127, image)
