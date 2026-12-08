package main

// The addresses that the ingest has said it already has (in -remote mode), kept in memory for the life of the run, so that the next pass over the same forum
// does not ask the ingest about them again.

import "sync"

var (
	knownMu    sync.Mutex
	knownLocal = map[string]struct{}{}
)

func knownHas(u string) bool {
	knownMu.Lock()
	defer knownMu.Unlock()
	_, ok := knownLocal[u]
	return ok
}

func knownAdd(u string) {
	knownMu.Lock()
	defer knownMu.Unlock()
	if len(knownLocal) > 6_000_000 { // far more than a run reads; start again rather than grow without end
		knownLocal = map[string]struct{}{}
	}
	knownLocal[u] = struct{}{}
}
