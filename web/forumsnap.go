package main

// A saved copy of the Forums index (forums-index.snap), so that a start of the web server does not have to read the whole posts file again (1.7 GB,
// several minutes). On start the copy is loaded and only the part of the posts file after it is read. The copy is written in the background every
// 10 minutes (written to a new file and then renamed, so a half-written copy is never used). The posts file only grows, so a copy stays valid.

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

var forumSnapFile = fsData + "/forums-index.snap"

const forumSnapMagic5 = "FIDX5\n"   // compressed; the word lists of the older posts are in several files (forumwords.go): the count, then the end of each is saved here
const forumSnapMagic = "FIDX4\n"    // compressed; the word lists of the older posts are in ONE separate file, named by the number saved here (read only)
const forumSnapMagic3 = "FIDX3\n"   // compressed, with all word lists inside (loaded into memory, then moved to a file by the first compact)
const forumSnapMagicOld = "FIDX2\n" // not compressed, all word lists inside

var snapLE = binary.LittleEndian

type snapW struct {
	w   *bufio.Writer
	err error
}

func (s *snapW) data(v any) {
	if s.err == nil {
		s.err = binary.Write(s.w, snapLE, v)
	}
}
func (s *snapW) n(v int) { s.data(uint64(v)) }
func (s *snapW) str(t string) {
	s.n(len(t))
	if s.err == nil {
		_, s.err = s.w.WriteString(t)
	}
}
func snapPut[T any](s *snapW, v []T) {
	s.n(len(v))
	if len(v) > 0 {
		s.data(v)
	}
}

type snapR struct {
	r   *bufio.Reader
	err error
	buf []byte  // reused for every text read
	num [8]byte // reused for every number read
}

func (s *snapR) data(v any) {
	if s.err == nil {
		s.err = binary.Read(s.r, snapLE, v)
	}
}
// n reads a count or a length (it is used to make arrays: a number above 2^34 means that the copy is damaged)
func (s *snapR) n() int { return int(s.limited(1 << 34)) }

// big reads a position in the posts file. The file passed 2^34 bytes (16 GiB) in November 2026, and the limit of n() then made every saved copy
// "damaged": each start read the whole posts file again (25 minutes), and the forum search waited for it.
func (s *snapR) big() int64 { return int64(s.limited(1 << 50)) }

func (s *snapR) limited(max uint64) uint64 {
	if s.err != nil {
		return 0
	}
	if _, err := io.ReadFull(s.r, s.num[:]); err != nil {
		s.err = err
		return 0
	}
	v := snapLE.Uint64(s.num[:])
	if v > max {
		s.err = errors.New("snapshot: a number is too big")
	}
	return v
}
func (s *snapR) str() string {
	n := s.n()
	if s.err != nil || n > 1<<20 {
		if s.err == nil {
			s.err = errors.New("snapshot: a text is too long")
		}
		return ""
	}
	if cap(s.buf) < n {
		s.buf = make([]byte, n+256)
	}
	b := s.buf[:n]
	if _, err := io.ReadFull(s.r, b); err != nil {
		s.err = err
	}
	return string(b)
}
func snapGet[T any](s *snapR) []T {
	n := s.n()
	if s.err != nil || n == 0 {
		return nil
	}
	out := make([]T, n)
	s.data(out)
	return out
}

// saveSnap writes the whole index to forums-index.snap (the index is read-locked while it is written; searches go on, new posts wait).
func (x *fIndex) saveSnap() error {
	x.mu.RLock()
	defer x.mu.RUnlock()
	tmp := forumSnapFile + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	// the copy is compressed: loading it was waiting for the disk (750 MB), and the compressed file is a third of that
	f.WriteString(forumSnapMagic5)
	gz, _ := gzip.NewWriterLevel(f, gzip.BestSpeed)
	s := &snapW{w: bufio.NewWriterSize(gz, 1<<20)}
	s.n(int(x.off))
	s.n(len(x.wfs)) // the word files, oldest posts first: each is named by the post it ends at
	for _, w := range x.wfs {
		s.n(w.cut)
	}
	snapPut(s, x.offs)
	snapPut(s, x.lens)
	snapPut(s, x.score)
	snapPut(s, x.comments)
	snapPut(s, x.pub)
	snapPut(s, x.comm)
	snapPut(s, x.alive)
	snapPut(s, x.plat)
	snapPut(s, x.instOf)
	s.n(len(x.commNames))
	for _, c := range x.commNames {
		s.str(c)
	}
	s.n(len(x.instNames))
	for _, c := range x.instNames {
		s.str(c)
	}
	inN := make([]int32, len(x.instN))
	for i, v := range x.instN {
		inN[i] = int32(v)
	}
	snapPut(s, inN)
	s.n(len(x.servers))
	for h := range x.servers {
		s.str(h)
	}
	s.n(x.n)
	for _, v := range x.platN {
		s.n(v)
	}
	keys, vals := make([]uint64, 0, len(x.urlSeen)), make([]uint32, 0, len(x.urlSeen))
	for k, v := range x.urlSeen {
		keys, vals = append(keys, k), append(vals, v)
	}
	snapPut(s, keys)
	snapPut(s, vals)
	for _, m := range []map[string][]uint32{x.post, x.title} {
		s.n(len(m))
		for w, ids := range m {
			s.str(w)
			snapPut(s, ids)
		}
	}
	s.w.WriteString(forumSnapMagic5)
	if s.err == nil {
		s.err = s.w.Flush()
	}
	if cerr := gz.Close(); s.err == nil {
		s.err = cerr
	}
	if cerr := f.Close(); s.err == nil {
		s.err = cerr
	}
	if s.err != nil {
		os.Remove(tmp)
		return s.err
	}
	return os.Rename(tmp, forumSnapFile)
}

// loadForumSnap reads the saved copy; ok is false when there is none or it is not complete (then the posts file is read from the start).
func loadForumSnap() (*fIndex, bool) {
	f, err := os.Open(forumSnapFile)
	if err != nil {
		log.Printf("forums: no saved index copy (%v); reading the posts file", err)
		return nil, false
	}
	defer f.Close()
	head := make([]byte, len(forumSnapMagic))
	if _, err := io.ReadFull(f, head); err != nil || (string(head) != forumSnapMagic5 && string(head) != forumSnapMagic && string(head) != forumSnapMagic3 && string(head) != forumSnapMagicOld) {
		log.Printf("forums: the saved index copy is not usable (its start is %q: %v); reading the posts file", head, err)
		return nil, false
	}
	log.Printf("forums: reading the saved index copy (%s)", strings.TrimSpace(string(head)))
	s := &snapR{}
	if string(head) == forumSnapMagicOld { // an older copy, not compressed
		s.r = bufio.NewReaderSize(f, 1<<20)
	} else {
		// decompressing runs in its own goroutine, so it goes on while the numbers and words are put into the maps
		gz, err := gzip.NewReader(bufio.NewReaderSize(f, 1<<20))
		if err != nil {
			return nil, false
		}
		pr, pw := io.Pipe()
		go func() { _, err := io.CopyBuffer(pw, gz, make([]byte, 1<<20)); pw.CloseWithError(err) }()
		defer pr.Close()
		s.r = bufio.NewReaderSize(pr, 1<<20)
	}
	x := &fIndex{instID: map[string]uint32{}, commID: map[string]uint32{}, servers: map[string]bool{}, post: map[string][]uint32{}, title: map[string][]uint32{}, urlSeen: map[uint64]uint32{}}
	x.off = s.big()
	var cuts []int // the word files this copy was saved with, oldest posts first
	switch string(head) {
	case forumSnapMagic: // one file
		if cut := s.n(); cut > 0 && s.err == nil {
			cuts = []int{cut}
		}
	case forumSnapMagic5: // a count, then the files
		n := s.n()
		if n < 0 || n > 64 || s.err != nil {
			log.Printf("forums: the saved index copy is not usable (%d word files, %v); reading the posts file", n, s.err)
			return nil, false
		}
		for i := 0; i < n; i++ {
			cuts = append(cuts, s.n())
		}
	}
	for i, cut := range cuts {
		wf, err := openWordFile(wordFilePath(cut))
		if err != nil || wf.cut != cut || cut <= 0 || (i > 0 && cut <= cuts[i-1]) {
			if err == nil {
				wf.close()
			}
			for _, w := range x.wfs {
				w.close()
			}
			log.Printf("forums: a word file for the saved index copy is not usable (%v); reading the posts file", err)
			return nil, false
		}
		x.wfs = append(x.wfs, wf)
	}
	x.offs = snapGet[int64](s)
	x.lens = snapGet[uint32](s)
	x.score = snapGet[int32](s)
	x.comments = snapGet[int32](s)
	x.pub = snapGet[int64](s)
	x.comm = snapGet[uint32](s)
	x.alive = snapGet[bool](s)
	x.plat = snapGet[uint8](s)
	x.instOf = snapGet[uint32](s)
	for i, n := 0, s.n(); i < n && s.err == nil; i++ {
		c := s.str()
		x.commID[c] = uint32(len(x.commNames))
		x.commNames = append(x.commNames, c)
	}
	for i, n := 0, s.n(); i < n && s.err == nil; i++ {
		c := s.str()
		x.instID[c] = uint32(len(x.instNames))
		x.instNames = append(x.instNames, c)
	}
	for _, v := range snapGet[int32](s) {
		x.instN = append(x.instN, int(v))
	}
	for i, n := 0, s.n(); i < n && s.err == nil; i++ {
		x.servers[s.str()] = true
	}
	x.n = s.n()
	for i := range x.platN {
		x.platN[i] = s.n()
	}
	keys, vals := snapGet[uint64](s), snapGet[uint32](s)
	if len(keys) != len(vals) {
		log.Printf("forums: the saved index copy is not usable (%d url keys, %d values); reading the posts file", len(keys), len(vals))
		return nil, false
	}
	for i, k := range keys {
		x.urlSeen[k] = vals[i]
	}
	for _, m := range []map[string][]uint32{x.post, x.title} {
		for i, n := 0, s.n(); i < n && s.err == nil; i++ {
			w := s.str()
			m[w] = snapGet[uint32](s)
		}
	}
	tail := make([]byte, len(forumSnapMagic))
	if s.err != nil {
		log.Printf("forums: the saved index copy is not usable (%v); reading the posts file", s.err)
		return nil, false
	}
	if _, err := io.ReadFull(s.r, tail); err != nil || string(tail) != string(head) {
		log.Printf("forums: the saved index copy is not usable (its end is not the end marker: %v); reading the posts file", err)
		return nil, false
	}
	// the arrays must agree with each other
	np := len(x.offs)
	if len(x.lens) != np || len(x.score) != np || len(x.comments) != np || len(x.pub) != np || len(x.comm) != np || len(x.alive) != np || len(x.plat) != np || len(x.instOf) != np {
		log.Printf("forums: the saved index copy is not usable (the arrays differ: offs %d lens %d score %d comments %d pub %d comm %d alive %d plat %d instOf %d); reading the posts file",
			np, len(x.lens), len(x.score), len(x.comments), len(x.pub), len(x.comm), len(x.alive), len(x.plat), len(x.instOf))
		return nil, false
	}
	if st, err := os.Stat(lemmyPostsFile); err != nil || st.Size() < x.off || x.wfCut() > np {
		size := int64(-1)
		if st != nil {
			size = st.Size()
		}
		log.Printf("forums: the saved index copy is not usable (posts file %d bytes, copy reaches %d; last word file ends at post %d, copy has %d posts: %v); reading the posts file", size, x.off, x.wfCut(), np, err)
		return nil, false
	}
	log.Printf("forums: loaded the saved index copy: %d posts, then reading the posts file from byte %d", x.n, x.off)
	return x, true
}

// snapLoop writes the copy now and then (the first time after the index is ready if there was no copy, then every 10 minutes if the file grew).
func snapLoop(x *fIndex, haveCopy bool, copyOff int64) {
	// The copy covers the posts file up to copyOff, NOT up to what update() has read since: before, savedOff was taken after that read, so a start that had
	// read 2 GB of newer posts believed they were saved, and no new copy was written for the next 64 MB. Every deploy then read the same 2 GB again,
	// and the forum search waited for minutes.
	var savedOff int64 = -1
	if haveCopy {
		savedOff = copyOff
	}
	lastSave := time.Now()
	for {
		x.mu.RLock()
		off := x.off
		x.mu.RUnlock()
		compact := x.needCompact()
		// Writing the copy costs 129 MB of disk writes, however few posts came in: so only when the posts file has grown by 64 MB, or has
		// grown at all and six hours have passed. (A start reads the posts after the copy: 64 MB of them takes seconds.)
		grew := savedOff < 0 || off-savedOff >= 64<<20 || (off != savedOff && time.Since(lastSave) >= 6*time.Hour)
		if grew || compact {
			t := time.Now()
			var oldWords []string
			if compact { // the word lists of the newest posts go into a file, out of memory
				var err error
				if oldWords, err = x.compact(); err != nil {
					log.Printf("forums: writing the word file failed: %v", err)
				} else {
					log.Printf("forums: word file written (%s)", time.Since(t).Round(time.Second))
				}
			}
			if err := x.saveSnap(); err != nil {
				log.Printf("forums: saving the index copy failed: %v", err)
			} else {
				savedOff = off
				lastSave = time.Now()
				x.mu.Lock()
				oldWords = append(oldWords, x.pendingOld...) // the ones that a compaction during the load merged away
				x.pendingOld = nil
				x.mu.Unlock()
				for _, p := range oldWords { // merged into the new file, and no saved copy names them any more
					os.Remove(p)
				}
				log.Printf("forums: saved the index copy (%s)", time.Since(t).Round(time.Second))
			}
		}
		time.Sleep(10 * time.Minute) // looking is free; only writing costs
	}
}
