package main

// Oink, the Flowsearch privacy-sniffing pig (drawn from simple shapes, see oink.svg). He sits in the heading of the privacy section
// of a website's page (/site/<website>).

import _ "embed"

//go:embed oink.svg
var oinkSVG string

// privHead is the "Privacy" heading with Oink in front of it.
func privHead() string {
	return `<h2 id=privacy style="display:flex;align-items:center;gap:10px"><span aria-hidden=true style="width:46px;height:46px;display:inline-block;flex:none">` + oinkSVG + `</span>Privacy</h2>`
}
