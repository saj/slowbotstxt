package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

//go:embed robots.txt
var body []byte

var bodylen = strconv.Itoa(len(body))

const wait = 8 * time.Second // between each write

func usage(w io.Writer) {
	fmt.Fprintf(w, "usage: %s [host]:port\n", prog)
}

func main() {
	log.SetFlags(0)

	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	if os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage(os.Stdout)
		os.Exit(0)
	}

	http.Handle("/", http.HandlerFunc(serve))

	s := http.Server{
		Addr:              os.Args[1],
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func serve(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	wrc := http.NewResponseController(w)

	if req.Method != "GET" {
		conn, _, err := wrc.Hijack()
		if err != nil {
			return
		}
		conn.Close()
		return
	}

	w.Header().Set("Content-Length", bodylen)
	w.Header().Set("Content-Type", "text/plain")

	s := bufio.NewScanner(bytes.NewBuffer(body))
	s.Split(bufio.ScanBytes)
	t := time.NewTicker(wait)
	defer t.Stop()
	for s.Scan() {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		d := time.Now().Add(10 * time.Second)
		if err := wrc.SetWriteDeadline(d); err != nil {
			return
		}
		if _, err := w.Write(s.Bytes()); err != nil {
			return
		}
		wrc.Flush()
	}
}

var prog = "slowbotstxt"

func init() {
	if len(os.Args) < 1 {
		return
	}
	prog = filepath.Base(os.Args[0])
}
