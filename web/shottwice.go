package main

// Some browsers send the button's request twice with the same ticket, and only show the answer to one of them. The
// second copy waits for the first one's check and gets the same verdict, so that both can answer alike.

import (
	"net/http"
	"sync"
	"time"
)

type shotVerdict struct {
	done chan struct{}
	ok   bool
}

var shotVerdicts sync.Map // the ticket header -> *shotVerdict

func shotPassShared(r *http.Request) bool {
	ticket := r.Header.Get("X-Shot-Ticket")
	if ticket == "" || len(ticket) > 300 {
		return shotPass(r)
	}
	mine := &shotVerdict{done: make(chan struct{})}
	if first, loaded := shotVerdicts.LoadOrStore(ticket, mine); loaded {
		v := first.(*shotVerdict)
		select {
		case <-v.done:
			return v.ok && shotRepeat(r)
		case <-time.After(18 * time.Second):
			return false
		}
	}
	mine.ok = shotPass(r)
	close(mine.done)
	time.AfterFunc(5*time.Minute, func() { shotVerdicts.Delete(ticket) })
	return mine.ok
}
