package main

// Flowsearch has no browser of its own at the moment. What needed one either works another way (screenshots from the
// Wayback Machine, wayback.go; privacy grades from the page's code, scrapytrack.go) or is switched off. These are the
// places the old browser code asks for one: it is told that there is none.

import "errors"

var errNoBrowser = errors.New("this feature is switched off: Flowsearch has no browser at the moment")

func buCreate() (id, cdpURL string, err error) { return "", "", errNoBrowser }

func buStop(string) {}

func bridgeDial(string) (*wsConn, error) { return nil, errNoBrowser }
