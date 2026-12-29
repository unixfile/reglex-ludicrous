// Package cassandra_cql has the lexer of chroma's cassandra_cql as machine code.
package cassandra_cql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(44, image)
