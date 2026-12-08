package main

// The word lists of the Forums index, kept in a file instead of in memory (forums-words-<n>.bin). The file is mapped into the address space, so the
// system keeps the parts that are used in its file cache and drops the rest when memory is needed; the program itself holds almost nothing.
// Only the posts that came after the file was written have their words in ordinary maps (fIndex.post / fIndex.title); now and then
// (fIndex.compact) both are merged into a new file.
//
// File layout (all numbers little endian):
//   header, 32 bytes: magic (8) | cut u64 (the file covers the posts 0 .. cut-1) | words in the "post" part u64 | words in the "title" part u64
//   two tables (post, title), 24 bytes for each word, sorted by word: text offset u64 | list offset u64 | text length u32 | list length u32
//   the texts of all words, then (aligned to 8) the lists of post numbers (u32, ascending)

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

const wfMagic = "FWRD1\n\x00\x00"

func wordFilePath(cut int) string { return fmt.Sprintf("%s/forums-words-%d.bin", fsData, cut) }

type wordFile struct {
	data []byte
	cut  int
	tab  [2][]byte
	n    [2]int
	path string
}

func openWordFile(path string) (*wordFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := st.Size()
	if size < 32 {
		return nil, errors.New("word file: too short")
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, int(size), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	w := &wordFile{data: data, path: path}
	le := binary.LittleEndian
	if string(data[:8]) != wfMagic {
		w.close()
		return nil, errors.New("word file: wrong magic")
	}
	w.cut = int(le.Uint64(data[8:]))
	w.n[0], w.n[1] = int(le.Uint64(data[16:])), int(le.Uint64(data[24:]))
	pos := uint64(32)
	for s := 0; s < 2; s++ {
		end := pos + uint64(w.n[s])*24
		if w.n[s] < 0 || end > uint64(size) {
			w.close()
			return nil, errors.New("word file: a table is outside the file")
		}
		w.tab[s] = data[pos:end]
		pos = end
		if w.n[s] > 0 { // the last entry must lie inside the file too
			_, sl, lo, ln := w.ent(s, w.n[s]-1)
			if lo+uint64(ln)*4 > uint64(size) || sl > 1<<20 {
				w.close()
				return nil, errors.New("word file: not complete")
			}
		}
	}
	return w, nil
}

func (w *wordFile) close() {
	if w.data != nil {
		syscall.Munmap(w.data)
		w.data = nil
	}
}

func (w *wordFile) ent(sec, i int) (so uint64, sl uint32, lo uint64, ln uint32) {
	e := w.tab[sec][i*24 : i*24+24]
	le := binary.LittleEndian
	return le.Uint64(e), le.Uint32(e[16:]), le.Uint64(e[8:]), le.Uint32(e[20:])
}

func (w *wordFile) word(sec, i int) string {
	so, sl, _, _ := w.ent(sec, i)
	if sl == 0 {
		return ""
	}
	return unsafe.String(&w.data[so], int(sl))
}

func (w *wordFile) list(sec, i int) []uint32 {
	_, _, lo, ln := w.ent(sec, i)
	if ln == 0 {
		return nil
	}
	return unsafe.Slice((*uint32)(unsafe.Pointer(&w.data[lo])), int(ln))
}

func (w *wordFile) lower(sec int, t string) int {
	return sort.Search(w.n[sec], func(i int) bool { return w.word(sec, i) >= t })
}

// find: the list of one word, nil when it is not there.
func (w *wordFile) find(sec int, t string) []uint32 {
	i := w.lower(sec, t)
	if i < w.n[sec] && w.word(sec, i) == t {
		return w.list(sec, i)
	}
	return nil
}

// prefix: every word that starts with t, with its list.
func (w *wordFile) prefix(sec int, t string, fn func(word string, l []uint32)) {
	for i := w.lower(sec, t); i < w.n[sec]; i++ {
		wd := w.word(sec, i)
		if !strings.HasPrefix(wd, t) {
			return
		}
		fn(wd, w.list(sec, i))
	}
}

// mergeSec goes through the words of the files (each sorted, and covering later posts than the one before it) and of the (sorted) extra words
// together, in order. For every word fn gets its lists in post order: the one of each file that has the word, then the extra one. The slice is
// reused: fn must not keep it.
func mergeSec(bases []*wordFile, sec int, delta map[string][]uint32, dkeys []string, fn func(word string, lists [][]uint32)) {
	bi := make([]int, len(bases))
	di := 0
	lists := make([][]uint32, 0, len(bases)+1)
	for {
		best, have := "", false // the smallest word at the front of the files and of the extra words
		for k, b := range bases {
			if bi[k] < b.n[sec] {
				if w := b.word(sec, bi[k]); !have || w < best {
					best, have = w, true
				}
			}
		}
		if di < len(dkeys) {
			if w := dkeys[di]; !have || w < best {
				best, have = w, true
			}
		}
		if !have {
			return
		}
		lists = lists[:0]
		for k, b := range bases {
			if bi[k] < b.n[sec] && b.word(sec, bi[k]) == best {
				lists = append(lists, b.list(sec, bi[k]))
				bi[k]++
			}
		}
		if di < len(dkeys) && dkeys[di] == best {
			lists = append(lists, delta[best])
			di++
		}
		fn(best, lists)
	}
}

func putU32s(bw *bufio.Writer, l []uint32) {
	if len(l) > 0 {
		bw.Write(unsafe.Slice((*byte)(unsafe.Pointer(&l[0])), len(l)*4))
	}
}

// writeWordFile writes a file that ends at post cut-1: the words of the files in bases (in post order, none at all for a file that only holds new posts)
// plus the words in delta (the posts after them).
func writeWordFile(path string, cut int, bases []*wordFile, delta [2]map[string][]uint32) error {
	var dkeys [2][]string
	for s := 0; s < 2; s++ {
		for k := range delta[s] {
			dkeys[s] = append(dkeys[s], k)
		}
		sort.Strings(dkeys[s])
	}
	var n [2]int
	var strTot uint64
	for s := 0; s < 2; s++ {
		mergeSec(bases, s, delta[s], dkeys[s], func(w string, lists [][]uint32) { n[s]++; strTot += uint64(len(w)) })
	}
	s0 := 32 + uint64(n[0]+n[1])*24
	l0 := (s0 + strTot + 7) &^ 7
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	bw := bufio.NewWriterSize(f, 1<<20)
	le := binary.LittleEndian
	var hdr [32]byte
	copy(hdr[:], wfMagic)
	le.PutUint64(hdr[8:], uint64(cut))
	le.PutUint64(hdr[16:], uint64(n[0]))
	le.PutUint64(hdr[24:], uint64(n[1]))
	bw.Write(hdr[:])
	so, lo := s0, l0
	var e [24]byte
	for s := 0; s < 2; s++ {
		mergeSec(bases, s, delta[s], dkeys[s], func(w string, lists [][]uint32) {
			ln := 0
			for _, l := range lists {
				ln += len(l)
			}
			le.PutUint64(e[0:], so)
			le.PutUint64(e[8:], lo)
			le.PutUint32(e[16:], uint32(len(w)))
			le.PutUint32(e[20:], uint32(ln))
			bw.Write(e[:])
			so += uint64(len(w))
			lo += uint64(ln) * 4
		})
	}
	for s := 0; s < 2; s++ {
		mergeSec(bases, s, delta[s], dkeys[s], func(w string, lists [][]uint32) { bw.WriteString(w) })
	}
	bw.Write(make([]byte, l0-(s0+strTot)))
	for s := 0; s < 2; s++ {
		mergeSec(bases, s, delta[s], dkeys[s], func(w string, lists [][]uint32) {
			for _, l := range lists {
				putU32s(bw, l)
			}
		})
	}
	err = bw.Flush()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

// gather: the lists of the words of the index that count as a match for a search word t (the same rule as wordMatches): t itself, with an s or es,
// without its s, and (for words of 4 letters or more) every word that starts with it. m holds the words of the newest posts, the file the rest.
func (x *fIndex) gather(sec int, m map[string][]uint32, t string) [][]uint32 {
	var out [][]uint32
	add := func(w string) {
		if l, ok := m[w]; ok {
			out = append(out, l)
		}
		for _, wf := range x.wfs { // the files, oldest posts first
			if l := wf.find(sec, w); l != nil {
				out = append(out, l)
			}
		}
	}
	add(t)
	add(t + "s")
	add(t + "es")
	if len(t) >= 4 {
		if strings.HasSuffix(t, "s") {
			add(strings.TrimSuffix(t, "s"))
		}
		for w, l := range m {
			if len(w) > len(t) && strings.HasPrefix(w, t) && w != t+"s" && w != t+"es" {
				out = append(out, l)
			}
		}
		for _, wf := range x.wfs {
			wf.prefix(sec, t, func(w string, l []uint32) {
				if len(w) > len(t) && w != t+"s" && w != t+"es" {
					out = append(out, l)
				}
			})
		}
	}
	return out
}

// needCompact: the file is missing, or many posts have come after it.
func (x *fIndex) needCompact() bool {
	x.mu.RLock()
	defer x.mu.RUnlock()
	if len(x.offs) == 0 {
		return false
	}
	// A compaction now only WRITES THE NEW POSTS, as one more small file (the files are never changed afterwards); the 3 GB base file is only written again
	// when there are wfMaxSegs files, merging them all. Before, every compaction rewrote the whole base file: 28 GB a day on the SSD.
	// 150,000 posts is what the newest posts may keep in memory (the web server uses about 1.4 GB of this box's 15 GB).
	return len(x.wfs) == 0 || len(x.offs)-x.wfCut() > 150000
}

// wfMaxSegs: with this many word files (the base file and the small ones after it) they are merged into one new base file.
const wfMaxSegs = 9

// wfCut is the number of posts the word files cover (the posts after it are in the maps). The caller holds x.mu.
func (x *fIndex) wfCut() int {
	if len(x.wfs) == 0 {
		return 0
	}
	return x.wfs[len(x.wfs)-1].cut
}

// compact moves the words of the newest posts out of memory into a file; it returns the paths of files that are no longer used (to be deleted
// once the index copy that names the new files is saved). Usually it writes ONE NEW SMALL FILE that holds only those posts and keeps the older files
// as they are; every wfMaxSegs files it merges all of them into one. New posts wait while it writes; searches go on.
func (x *fIndex) compact() (oldPaths []string, err error) {
	x.cmu.Lock() // the load and the snapshot loop must not write word files at the same time
	defer x.cmu.Unlock()
	x.mu.RLock()
	cut := len(x.offs)
	if cut == 0 || (len(x.wfs) > 0 && x.wfCut() == cut) {
		x.mu.RUnlock()
		return nil, nil
	}
	merge := len(x.wfs) >= wfMaxSegs // false for the first file and for an ordinary small file
	var bases []*wordFile
	if merge {
		bases = x.wfs
	}
	path := wordFilePath(cut)
	err = writeWordFile(path+".tmp", cut, bases, [2]map[string][]uint32{x.post, x.title})
	x.mu.RUnlock()
	if err != nil {
		return nil, err
	}
	if err = os.Rename(path+".tmp", path); err != nil {
		return nil, err
	}
	nw, err := openWordFile(path)
	if err != nil {
		return nil, err
	}
	x.mu.Lock()
	old := x.wfs
	if merge {
		x.wfs = []*wordFile{nw}
	} else {
		x.wfs = append(append([]*wordFile(nil), x.wfs...), nw)
	}
	for _, mp := range []*map[string][]uint32{&x.post, &x.title} { // what came after the cut stays in (new, small) maps; the big ones are dropped
		keep := map[string][]uint32{}
		for w, l := range *mp {
			if i := sort.Search(len(l), func(i int) bool { return l[i] >= uint32(cut) }); i < len(l) {
				keep[w] = append([]uint32(nil), l[i:]...)
			}
		}
		*mp = keep
	}
	x.mu.Unlock()
	debug.FreeOSMemory()
	if merge { // the merged files are no longer used
		for _, w := range old {
			w.close()
			oldPaths = append(oldPaths, w.path)
		}
	}
	return oldPaths, nil
}
