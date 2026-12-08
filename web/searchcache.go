package main

// Answers of the index to a search are kept for 5 minutes, in memory only. When the same search arrives many times at
// once, the index is asked once and everybody gets that answer. The size is bounded (entries and hits together).

import (
	"slices"
	"sync"
	"time"

	"mysearch/sgindex"
)

const (
	scKeep       = 5 * time.Minute
	scMaxEntries = 5000
	scMaxHits    = 2_000_000 // all entries together; roughly 100 MB at most
)

type scEntry struct {
	groups [][]string
	hits   []sgindex.Hit
	total  int
	ok     bool
	at     time.Time
	ready  chan struct{} // closed when the index has answered
}

var (
	scMu    sync.Mutex
	scMap   = map[string]*scEntry{}
	scOrder []string // oldest first
	scHits  int
)

// copies, so that a caller who sorts or cuts its answer does not change the kept one
func (e *scEntry) copy() ([][]string, []sgindex.Hit, int) {
	var g [][]string
	if e.groups != nil {
		g = make([][]string, len(e.groups))
		for i := range e.groups {
			g[i] = slices.Clone(e.groups[i])
		}
	}
	return g, slices.Clone(e.hits), e.total
}

func scDropOldest() {
	q := scOrder[0]
	scOrder = scOrder[1:]
	if e := scMap[q]; e != nil {
		scHits -= len(e.hits)
		delete(scMap, q)
	}
}

// searchCached gives the kept answer for q, or asks (once for all who want it right now). A failed question is not kept.
func searchCached(q string, ask func() ([][]string, []sgindex.Hit, int, bool)) ([][]string, []sgindex.Hit, int) {
	scMu.Lock()
	if e := scMap[q]; e != nil {
		select {
		case <-e.ready:
			if time.Since(e.at) < scKeep {
				scMu.Unlock()
				return e.copy()
			}
		default: // being asked at this moment
			scMu.Unlock()
			<-e.ready
			return e.copy()
		}
		scHits -= len(e.hits)
		delete(scMap, q)
		if i := slices.Index(scOrder, q); i >= 0 {
			scOrder = slices.Delete(scOrder, i, i+1)
		}
	}
	e := &scEntry{ready: make(chan struct{})}
	scMap[q] = e
	scMu.Unlock()

	defer func() { // also when asking panics: nobody may wait for ever
		scMu.Lock()
		if e.ok {
			e.at = time.Now()
			scOrder = append(scOrder, q)
			scHits += len(e.hits)
			for len(scOrder) > 1 && (len(scOrder) > scMaxEntries || scHits > scMaxHits) {
				scDropOldest()
			}
		} else {
			delete(scMap, q)
		}
		close(e.ready)
		scMu.Unlock()
	}()
	e.groups, e.hits, e.total, e.ok = ask()
	return e.copy()
}
