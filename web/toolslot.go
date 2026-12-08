package main

import (
	"html"
	"strings"
)

// The tools (instant.go, instant2.go: calculator, units, the time in a city, dice, colours, passwords, hashes ...) run in the visitor's browser now: the same
// code, compiled to WebAssembly (instantwasm/build.sh, served from /flowcdn/vendor/flowsearch-tools.wasm). A page only leaves a slot that the script fills;
// the server does not work the answer out, and nothing the visitor types into a tool (a password length, a text to hash) is used by it.

// toolSlot is the empty place on a search page where the answer of a tool appears, when the search is one. The script loads the tools only if the search
// looks like one (a number, an operator, a word that a tool knows).
func toolSlot(q string) string {
	q = strings.TrimSpace(q)
	if q == "" || len(q) > 200 {
		return ""
	}
	return `<div class="ia-slot" data-flow-tool data-q="` + html.EscapeString(q) + `"></div><script src="/flowcdn/vendor/flowsearch-tools.js?v=1" defer></script>`
}
