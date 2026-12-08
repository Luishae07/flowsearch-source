package main

// memReport: a heap profile and the Go memory numbers on 127.0.0.1:18899, a port of its own (not behind the front proxy and not on the public routes).
//   curl -s 127.0.0.1:18899/heap      what holds the memory, biggest first (text)
//   curl -s 127.0.0.1:18899/stats     heap, in use, idle, returned to the system, GC count (JSON)
// Only one web server of the two that run during a deploy gets the port; the other one logs it and goes on.

import (
	"encoding/json"
	"log"
	"net/http"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"time"
)

func memReport() {
	// memory that Go has freed stays reserved from the system for a long time (2 GB idle after the forum index was loaded): once a minute it is given back
	go func() {
		for range time.Tick(time.Minute) {
			debug.FreeOSMemory()
		}
	}()
	mux := http.NewServeMux()
	mux.HandleFunc("/heap", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		pprof.Lookup("heap").WriteTo(w, 1)
	})
	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"heap_alloc_mb": m.HeapAlloc >> 20, "heap_inuse_mb": m.HeapInuse >> 20, "heap_idle_mb": m.HeapIdle >> 20, "heap_released_mb": m.HeapReleased >> 20,
			"sys_mb": m.Sys >> 20, "next_gc_mb": m.NextGC >> 20, "num_gc": m.NumGC, "gc_cpu_fraction": m.GCCPUFraction, "goroutines": runtime.NumGoroutine(),
		})
	})
	// during a deploy the old server still holds the port: this one tries again every 20 seconds until it is free
	for {
		if err := (&http.Server{Addr: "127.0.0.1:18899", Handler: mux}).ListenAndServe(); err != nil {
			log.Printf("memreport: %v (again in 20 s)", err)
			time.Sleep(20 * time.Second)
		}
	}
}
