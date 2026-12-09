// Package examples embeds the sample resume that resb init writes out.
package examples

import _ "embed"

//go:embed example.resume.json
var Resume []byte
