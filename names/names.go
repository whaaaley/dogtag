// Package names holds the list of kinds that Conventional Files names are made of.
package names

import _ "embed" // for standard.json

//go:embed standard.json
var standard []byte
