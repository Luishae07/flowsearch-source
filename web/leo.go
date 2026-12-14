package main

// Leo, the Flowsearch cartographer lion (drawn from simple shapes, see leo.svg). He sits above the headline on the home page.

import _ "embed"

//go:embed leo.svg
var leoSVG string

const leoCSS = `.nv-leo{width:96px;height:96px;margin:0 auto 8px}.nv-leo svg{width:100%;height:100%;display:block}`
