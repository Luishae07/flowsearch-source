// shot: Flowsearch's screenshot and grading program.
//
//	shot worker [de|grade|grade-eu]   takes what the web server puts in its queue (runs as root)
//	shot vpnswitch                    lets the sitemap fetcher have its turn at the one VPN tunnel
//	shot --serve                      the browser side, run caged by darkshot.sh
//	shot https://example.org/         one picture to standard output, also caged by darkshot.sh
//
// Never start the browser side outside darkshot.sh, which locks it down.
// Build: CGO_ENABLED=0 go build -trimpath -o darkshot/shot ./darkshot
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// serve: each line holds one or more addresses; each is answered in order with "OK <length>" and a PNG, or "ERR <why>".
func serve() {
	warm := func() { // the browser is started before it is asked for, so that no picture waits for it
		if !grade {
			if _, err := fox.start(); err != nil {
				say("browser: %v", err)
			}
		}
	}
	warm()
	out := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(out, "READY")
	out.Flush()
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(nil, 1<<20)
	for in.Scan() {
		for _, a := range takeMany(strings.Fields(in.Text()), "png") {
			if a.err != nil {
				why := strings.Join(strings.Fields(a.err.Error()), " ")
				fmt.Fprintf(out, "ERR %.300s\n", why)
			} else {
				fmt.Fprintf(out, "OK %d\n", len(a.data))
				out.Write(a.data)
			}
			out.Flush()
		}
		warm() // after most pages or a failure the fresh one is started now
	}
	fox.close()
}

func main() {
	arg := ""
	if len(os.Args) > 1 {
		arg = os.Args[1]
	}
	switch arg {
	case "worker":
		worker(os.Args[2:])
	case "vpnswitch":
		vpnswitch()
	case "--serve":
		serve()
	case "":
		fmt.Fprintln(os.Stderr, "usage: shot worker|vpnswitch|--serve|<address>")
		os.Exit(2)
	default:
		form := os.Getenv("DARKSHOT_FORMAT")
		if form == "" {
			form = "jxl"
		}
		a := takeMany([]string{arg}, form)[0]
		fox.close()
		if a.err != nil {
			fmt.Fprintln(os.Stderr, a.err)
			os.Exit(1)
		}
		os.Stdout.Write(a.data)
	}
}
