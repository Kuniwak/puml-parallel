// The module the Go glue compiles printer_retry_go.puml into, for an
// editor to read defs/ and module/ by; the compiler writes its own.
module csdfgo

go 1.27.3

require github.com/Kuniwak/puml-parallel/v12 v12.0.0

replace github.com/Kuniwak/puml-parallel/v12 => ../../..
