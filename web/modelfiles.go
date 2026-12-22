package main

// Disk-based handling of .glb files for community models. Nothing here reads a whole model into memory: a .glb is opened as a file, its small JSON part is
// read, and its big binary part is only ever read or copied in pieces (io.SectionReader, io.Copy). Pictures are decoded one at a time and written to disk.
//   openGLB / checkGLBFile    look at a .glb in place and say if it is sound
//   shrinkGLBFile             picture by picture: shrink, strip hidden data, blur faces and number plates; the new .glb is written to disk
//   binOut / writeGLB         write the binary part to a temporary file in pieces, then join header + JSON + binary into a .glb on disk

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg" // only to read a picture's size from its header; the server never decodes the pixels of a picture
	_ "image/png"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	glbMagic         = 0x46546C67
	glbChunkJSON     = 0x4E4F534A
	glbChunkBIN      = 0x004E4942
	glbMaxJSON       = 64 << 20
	pictureMaxSide   = 8192
	pictureMaxPixels = 50_000_000
	modelTextureMax  = 2048 // the longest side of any picture inside a published model, in pixels
)

func jnum(v any) int {
	f, _ := v.(float64)
	return int(f)
}

type glbFile struct {
	f              *os.File
	size           int64
	js             []byte // the JSON part
	binOff, binLen int64  // where the binary part is inside the file
}

func openGLB(path string) (*glbFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	var hdr [12]byte
	if _, err := f.ReadAt(hdr[:], 0); err != nil || binary.LittleEndian.Uint32(hdr[0:]) != glbMagic || binary.LittleEndian.Uint32(hdr[4:]) != 2 || int64(binary.LittleEndian.Uint32(hdr[8:])) != st.Size() {
		f.Close()
		return nil, fmt.Errorf("this is not a valid .glb file (binary glTF 2.0)")
	}
	g := &glbFile{f: f, size: st.Size()}
	for off := int64(12); off+8 <= g.size; {
		var h [8]byte
		if _, err := f.ReadAt(h[:], off); err != nil {
			f.Close()
			return nil, fmt.Errorf("the file is cut off")
		}
		n, typ := int64(binary.LittleEndian.Uint32(h[:4])), binary.LittleEndian.Uint32(h[4:])
		if off+8+n > g.size {
			f.Close()
			return nil, fmt.Errorf("the file is cut off")
		}
		switch typ {
		case glbChunkJSON:
			if n > glbMaxJSON {
				f.Close()
				return nil, fmt.Errorf("the model description inside the file is too large")
			}
			g.js = make([]byte, n)
			if _, err := f.ReadAt(g.js, off+8); err != nil {
				f.Close()
				return nil, fmt.Errorf("the file is cut off")
			}
		case glbChunkBIN:
			if g.binLen == 0 {
				g.binOff, g.binLen = off+8, n
			}
		}
		off += 8 + n
	}
	if g.js == nil || g.binLen == 0 {
		f.Close()
		return nil, fmt.Errorf("the file has no glTF 2.0 data")
	}
	return g, nil
}

func (g *glbFile) close() { g.f.Close() }

func (g *glbFile) section(off, n int64) *io.SectionReader {
	return io.NewSectionReader(g.f, g.binOff+off, n)
}

// checkGLBFile makes sure the file is a self-contained glTF binary that the earth's viewer can read
func checkGLBFile(path string) error {
	g, err := openGLB(path)
	if err != nil {
		return err
	}
	defer g.close()
	var doc struct {
		Asset              struct{ Version string }
		ExtensionsRequired []string
		Buffers            []struct{ URI string }
		Images             []struct {
			URI        string
			BufferView *int
		}
		BufferViews []struct{ Buffer, ByteOffset, ByteLength int }
		Accessors   []struct{ Count int }
		Meshes      []json.RawMessage
	}
	if json.Unmarshal(g.js, &doc) != nil {
		return fmt.Errorf("the model description inside the file is broken")
	}
	if doc.Asset.Version != "2.0" {
		return fmt.Errorf("the file has no glTF 2.0 data")
	}
	if len(doc.ExtensionsRequired) > 0 {
		return fmt.Errorf("the file needs extensions (%s) that the earth cannot show yet; please export it without Draco or meshopt compression", strings.Join(doc.ExtensionsRequired, ", "))
	}
	for _, bf := range doc.Buffers {
		if bf.URI != "" {
			return fmt.Errorf("the file must hold all its data inside (no links to other files)")
		}
	}
	if len(doc.Meshes) == 0 || len(doc.Meshes) > 2000 || len(doc.Images) > convMaxPictures {
		return fmt.Errorf("the file must have 1 to 2000 meshes and at most %d pictures", convMaxPictures)
	}
	total := 0
	for _, a := range doc.Accessors {
		total += a.Count
	}
	if total > 120_000_000 {
		return fmt.Errorf("the model is too heavy (more than 120 million values)")
	}
	for _, v := range doc.BufferViews {
		if v.ByteOffset < 0 || v.ByteLength < 0 || int64(v.ByteOffset)+int64(v.ByteLength) > g.binLen {
			return fmt.Errorf("the file's data is out of range")
		}
	}
	for _, im := range doc.Images {
		if im.URI != "" || im.BufferView == nil || *im.BufferView < 0 || *im.BufferView >= len(doc.BufferViews) {
			return fmt.Errorf("the pictures must be inside the file")
		}
		v := doc.BufferViews[*im.BufferView]
		cfg, _, err := image.DecodeConfig(g.section(int64(v.ByteOffset), int64(v.ByteLength)))
		if err != nil {
			return fmt.Errorf("a picture in the file is not a valid JPEG or PNG")
		}
		if cfg.Width > pictureMaxSide || cfg.Height > pictureMaxSide || cfg.Width*cfg.Height > pictureMaxPixels {
			return fmt.Errorf("a picture is larger than %d x %d pixels (or more than %d million pixels); please shrink the textures", pictureMaxSide, pictureMaxSide, pictureMaxPixels/1_000_000)
		}
	}
	return nil
}

// ---- writing: the binary part goes to a temporary file in pieces ----

type binOut struct {
	f *os.File
	w *bufio.Writer
	n int64
}

func newBinOut(path string) (*binOut, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &binOut{f: f, w: bufio.NewWriterSize(f, 1<<20)}, nil
}

func (b *binOut) Write(p []byte) (int, error) {
	n, err := b.w.Write(p)
	b.n += int64(n)
	return n, err
}

func (b *binOut) pad() error {
	for b.n%4 != 0 {
		if err := b.w.WriteByte(0); err != nil {
			return err
		}
		b.n++
	}
	return nil
}

// view writes one piece (copied from r) as a new buffer view and returns its number
func (b *binOut) view(views *[]any, r io.Reader, target int) (int, int64, error) {
	if err := b.pad(); err != nil {
		return 0, 0, err
	}
	off := b.n
	n, err := io.Copy(b, r)
	if err != nil {
		return 0, 0, err
	}
	v := map[string]any{"buffer": float64(0), "byteOffset": float64(off), "byteLength": float64(n)}
	if target != 0 {
		v["target"] = float64(target)
	}
	*views = append(*views, v)
	return len(*views) - 1, n, nil
}

func (b *binOut) close() error {
	if err := b.pad(); err != nil {
		b.f.Close()
		return err
	}
	if err := b.w.Flush(); err != nil {
		b.f.Close()
		return err
	}
	return b.f.Close()
}

// writeGLB joins the JSON and the binary file into a .glb on disk (written in pieces, renamed when complete)
func writeGLB(dst string, doc map[string]any, binPath string) error {
	st, err := os.Stat(binPath)
	if err != nil {
		return err
	}
	if bufs, ok := doc["buffers"].([]any); ok && len(bufs) > 0 {
		if b0, ok := bufs[0].(map[string]any); ok {
			b0["byteLength"] = float64(st.Size())
		}
	} else {
		doc["buffers"] = []any{map[string]any{"byteLength": float64(st.Size())}}
	}
	js, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	for len(js)%4 != 0 {
		js = append(js, ' ')
	}
	total := int64(12+8+len(js)+8) + st.Size()
	if total > math.MaxUint32 {
		return fmt.Errorf("the finished model would be larger than 4 GB")
	}
	out, err := os.Create(dst + ".part")
	if err != nil {
		return err
	}
	bw := bufio.NewWriterSize(out, 1<<20)
	var h [20]byte
	binary.LittleEndian.PutUint32(h[0:], glbMagic)
	binary.LittleEndian.PutUint32(h[4:], 2)
	binary.LittleEndian.PutUint32(h[8:], uint32(total))
	binary.LittleEndian.PutUint32(h[12:], uint32(len(js)))
	binary.LittleEndian.PutUint32(h[16:], glbChunkJSON)
	bw.Write(h[:])
	bw.Write(js)
	var h2 [8]byte
	binary.LittleEndian.PutUint32(h2[0:], uint32(st.Size()))
	binary.LittleEndian.PutUint32(h2[4:], glbChunkBIN)
	bw.Write(h2[:])
	bf, err := os.Open(binPath)
	if err != nil {
		out.Close()
		return err
	}
	_, err = io.Copy(bw, bf)
	bf.Close()
	if err == nil {
		err = bw.Flush()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(dst + ".part")
		return err
	}
	return os.Rename(dst+".part", dst)
}

// ---- the privacy step, picture by picture ----

func blurHome() string {
	if v := os.Getenv("FLOWSEARCH_BLUR_DIR"); v != "" {
		return v
	}
	return "/srv/uploads/mysearch/blur"
}

// runBlur blurs the faces and number plates in every picture of the folder (in place) with the helper in the blur folder (blur.py: YuNet for faces, a
// YOLOv9 plate detector; both MIT). Any problem is an error: a model whose pictures could not be checked is not published.
func runBlur(dir string) (faces, plates int, detectors map[string]any, err error) {
	py, script := filepath.Join(blurHome(), "venv", "bin", "python"), filepath.Join(blurHome(), "blur.py")
	if _, e := os.Stat(py); e != nil {
		return 0, 0, nil, fmt.Errorf("the privacy check (blurring faces and number plates) is not available on the server right now; please try again later")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, py, "-I", script, dir)
	cmd.Env = []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "OMP_NUM_THREADS=4"}
	out, e := cmd.Output()
	if e != nil {
		log.Printf("models: blur helper failed: %v", e)
		return 0, 0, nil, fmt.Errorf("the privacy check (blurring faces and number plates) failed, so the model was not published; please try again later")
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var res struct {
		Faces     int            `json:"faces"`
		Plates    int            `json:"plates"`
		Detectors map[string]any `json:"detectors"`
	}
	if json.Unmarshal([]byte(lines[len(lines)-1]), &res) != nil {
		return 0, 0, nil, fmt.Errorf("the privacy check gave an answer that could not be read, so the model was not published")
	}
	return res.Faces, res.Plates, res.Detectors, nil
}

// stripJPEG copies a JPEG from r to w without decoding it, leaving out the sections that carry hidden data (EXIF and XMP with GPS and camera details,
// Photoshop data, comments). Only a few bytes are held at a time.
func stripJPEG(r io.Reader, w io.Writer) error {
	br := bufio.NewReaderSize(r, 1<<16)
	var soi [2]byte
	if _, err := io.ReadFull(br, soi[:]); err != nil || soi != [2]byte{0xFF, 0xD8} {
		return fmt.Errorf("a picture in the file is not a valid JPEG")
	}
	w.Write(soi[:])
	for {
		b, err := br.ReadByte()
		if err != nil {
			return fmt.Errorf("a JPEG picture is cut off")
		}
		if b != 0xFF {
			return fmt.Errorf("a JPEG picture is broken")
		}
		m, err := br.ReadByte()
		for err == nil && m == 0xFF { // padding
			m, err = br.ReadByte()
		}
		if err != nil {
			return fmt.Errorf("a JPEG picture is cut off")
		}
		if m == 0xD8 || m == 0x01 || (m >= 0xD0 && m <= 0xD7) { // markers without a length
			w.Write([]byte{0xFF, m})
			continue
		}
		var lb [2]byte
		if _, err := io.ReadFull(br, lb[:]); err != nil {
			return fmt.Errorf("a JPEG picture is cut off")
		}
		n := int64(lb[0])<<8 | int64(lb[1])
		if n < 2 {
			return fmt.Errorf("a JPEG picture is broken")
		}
		keep := !(m == 0xE1 || (m >= 0xE3 && m <= 0xED) || m == 0xEF || m == 0xFE) // keep JFIF (E0), the colour profile (E2) and Adobe (EE); drop the rest
		if keep {
			w.Write([]byte{0xFF, m, lb[0], lb[1]})
			if _, err := io.CopyN(w, br, n-2); err != nil {
				return fmt.Errorf("a JPEG picture is cut off")
			}
		} else if _, err := io.CopyN(io.Discard, br, n-2); err != nil {
			return fmt.Errorf("a JPEG picture is cut off")
		}
		if m == 0xDA { // the picture data itself follows: copy the rest as it is
			_, err := io.Copy(w, br)
			return err
		}
	}
}

// stripPNG copies a PNG without decoding it, leaving out every chunk that is not needed to show the picture (text, EXIF, time stamps)
func stripPNG(r io.Reader, w io.Writer) error {
	br := bufio.NewReaderSize(r, 1<<16)
	sig := make([]byte, 8)
	if _, err := io.ReadFull(br, sig); err != nil || string(sig) != "\x89PNG\r\n\x1a\n" {
		return fmt.Errorf("a picture in the file is not a valid PNG")
	}
	w.Write(sig)
	keep := map[string]bool{"IHDR": true, "PLTE": true, "IDAT": true, "IEND": true, "tRNS": true, "gAMA": true, "cHRM": true, "sRGB": true, "iCCP": true}
	for {
		var h [8]byte
		if _, err := io.ReadFull(br, h[:]); err != nil {
			return fmt.Errorf("a PNG picture is cut off")
		}
		n := int64(binary.BigEndian.Uint32(h[:4]))
		typ := string(h[4:])
		if keep[typ] {
			w.Write(h[:])
			if _, err := io.CopyN(w, br, n+4); err != nil { // the data and its checksum
				return fmt.Errorf("a PNG picture is cut off")
			}
		} else if _, err := io.CopyN(io.Discard, br, n+4); err != nil {
			return fmt.Errorf("a PNG picture is cut off")
		}
		if typ == "IEND" {
			return nil
		}
	}
}

// shrinkGLBFile cleans every picture of the model and blurs faces and number plates, and writes the new .glb to dst. It does not decode any picture: each
// must already be at most maxSide pixels long (the upload page shrinks pictures in the visitor's browser), which is read from its header; its hidden data
// is cut out by copying the bytes (stripJPEG, stripPNG). The geometry is copied from file to file. Nothing big is ever in memory.
func shrinkGLBFile(src, dst string, maxSide int, work string) (map[string]any, error) {
	g, err := openGLB(src)
	if err != nil {
		return nil, err
	}
	defer g.close()
	var doc map[string]any
	if json.Unmarshal(g.js, &doc) != nil {
		return nil, fmt.Errorf("the model description inside the file is broken")
	}
	views, _ := doc["bufferViews"].([]any)
	images, _ := doc["images"].([]any)
	tmp, err := os.MkdirTemp(work, "pics-")
	if err != nil {
		return nil, fmt.Errorf("could not start the privacy check")
	}
	defer os.RemoveAll(tmp)
	replaced := map[int]string{} // buffer view number -> the cleaned picture file
	for _, im := range images {
		m, _ := im.(map[string]any)
		bvf, ok := m["bufferView"].(float64)
		if !ok || int(bvf) >= len(views) {
			continue
		}
		bv := int(bvf)
		if _, done := replaced[bv]; done {
			continue
		}
		v, _ := views[bv].(map[string]any)
		off, n := int64(jnum(v["byteOffset"])), int64(jnum(v["byteLength"]))
		cfg, format, err := image.DecodeConfig(g.section(off, n)) // only the header is read
		if err != nil {
			return nil, fmt.Errorf("a picture in the file could not be read")
		}
		if max(cfg.Width, cfg.Height) > maxSide {
			return nil, fmt.Errorf("a picture is larger than %d pixels (it is %d x %d). The upload page shrinks pictures in your browser: please use it, or shrink the pictures before sending", maxSide, cfg.Width, cfg.Height)
		}
		ext := ".jpg"
		if format == "png" {
			ext = ".png"
		} else {
			m["mimeType"] = "image/jpeg"
		}
		p := filepath.Join(tmp, fmt.Sprintf("%d%s", bv, ext))
		pf, err := os.Create(p)
		if err != nil {
			return nil, fmt.Errorf("could not start the privacy check")
		}
		pw := bufio.NewWriterSize(pf, 1<<20)
		if format == "png" {
			err = stripPNG(g.section(off, n), pw)
		} else {
			err = stripJPEG(g.section(off, n), pw)
		}
		if err == nil {
			err = pw.Flush()
		}
		pf.Close()
		if err != nil {
			return nil, err
		}
		replaced[bv] = p
	}
	facesBlurred, platesBlurred, detectors := 0, 0, map[string]any{}
	if len(replaced) > 0 {
		if facesBlurred, platesBlurred, detectors, err = runBlur(tmp); err != nil {
			return nil, err
		}
		if err = jevFolderOK(tmp); err != nil {
			return nil, err
		}
	}
	bo, err := newBinOut(filepath.Join(work, "out.bin"))
	if err != nil {
		return nil, err
	}
	for i, vv := range views {
		v, _ := vv.(map[string]any)
		if err := bo.pad(); err != nil {
			bo.close()
			return nil, err
		}
		off := bo.n
		if p, ok := replaced[i]; ok {
			f, err := os.Open(p)
			if err != nil {
				bo.close()
				return nil, fmt.Errorf("the privacy check lost a picture, so the model was not published")
			}
			_, err = io.Copy(bo, f)
			f.Close()
			if err != nil {
				bo.close()
				return nil, err
			}
		} else if _, err := io.Copy(bo, g.section(int64(jnum(v["byteOffset"])), int64(jnum(v["byteLength"])))); err != nil {
			bo.close()
			return nil, err
		}
		v["byteOffset"] = float64(off)
		v["byteLength"] = float64(bo.n - off)
	}
	if err := bo.close(); err != nil {
		return nil, err
	}
	defer os.Remove(filepath.Join(work, "out.bin"))
	if err := writeGLB(dst, doc, filepath.Join(work, "out.bin")); err != nil {
		return nil, err
	}
	return map[string]any{"texture_max_px": maxSide, "pictures": len(images), "metadata_removed": true, "faces_blurred": facesBlurred, "plates_blurred": platesBlurred, "detectors": detectors}, nil
}
