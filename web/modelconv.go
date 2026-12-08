package main

// Turns the files of an uploaded 3D model into one .glb on disk. Accepted, as loose files (no zip files, so there is nothing to unpack):
//   .glb                       a binary glTF, used as it is
//   .gltf + .bin + pictures    glTF in several files: everything is copied into one .glb
//   .obj + .mtl + pictures     what OpenDroneMap, Meshroom, RealityCapture and others export; one mesh per material, with its picture
//   .ply                       a mesh with vertex colours (ascii or binary), the way some scanners and drone tools save it
//   .stl                       a mesh without colours or pictures (ascii or binary)
//
// NOTHING IS LOADED INTO MEMORY AS A WHOLE. Every file is read as a stream, twice where needed (the first pass measures the model, the second builds it).
// The points of an .obj go to temporary files that are memory-mapped, so the operating system pages them in and out and the program's own memory stays small;
// the finished geometry is written to a temporary binary file in pieces of about 1.5 million points and joined into the .glb at the end.
// Every file is checked on its own (kind, size) and the whole set is limited, before anything is read.

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const (
	convMaxTriangles = 20_000_000
	convMaxVertices  = 25_000_000
	convMaxPictures  = 60
	convMaxFiles     = 70
	convFlushVerts   = 250_000  // the most points of an .obj kept in memory before they are written out (about 30 MB)
	convMaxSmallFile = 64 << 20 // .mtl and .gltf descriptions are read whole; they are small by nature
)

var convExts = map[string]bool{".glb": true, ".gltf": true, ".bin": true, ".obj": true, ".mtl": true, ".jpg": true, ".jpeg": true, ".png": true, ".ply": true, ".stl": true}

func baseName(s string) string { return strings.ToLower(path.Base(strings.ReplaceAll(s, "\\", "/"))) }

// convertUpload decides from the file names what kind of model it is and makes a .glb of it. files maps each file's name to where it is on disk;
// dir is a work folder. It returns the path of the .glb (the uploaded file itself for a .glb).
func convertUpload(files map[string]string, dir string) (string, error) {
	var glbs, gltfs, objs, plys, stls []string
	for n := range files {
		switch path.Ext(n) {
		case ".glb":
			glbs = append(glbs, n)
		case ".gltf":
			gltfs = append(gltfs, n)
		case ".obj":
			objs = append(objs, n)
		case ".ply":
			plys = append(plys, n)
		case ".stl":
			stls = append(stls, n)
		}
	}
	kinds := 0
	for _, l := range [][]string{glbs, gltfs, objs, plys, stls} {
		if len(l) > 0 {
			kinds++
		}
	}
	if kinds != 1 {
		return "", fmt.Errorf("please send one model at a time: a .glb, or the files of a .gltf or .obj model, or a .ply or .stl file")
	}
	out := filepath.Join(dir, "converted.glb")
	switch {
	case len(glbs) == 1:
		if len(files) != 1 {
			return "", fmt.Errorf("a .glb already holds everything: please send it alone")
		}
		return files[glbs[0]], nil
	case len(gltfs) == 1:
		return out, gltfToGLBFile(files, gltfs[0], dir, out)
	case len(objs) >= 1:
		return out, objToGLBFile(files, dir, out)
	case len(plys) == 1 && len(files) == 1:
		return out, plyToGLBFile(files[plys[0]], dir, out)
	case len(stls) == 1 && len(files) == 1:
		return out, stlToGLBFile(files[stls[0]], dir, out)
	}
	return "", fmt.Errorf("a .ply or .stl file has to be sent alone, and a .glb or .gltf model must be a single model")
}

// ---- helpers: streams of floats on disk, memory maps, line reading ----

type f32Out struct {
	f   *os.File
	w   *bufio.Writer
	n   int64 // numbers written
	buf [4]byte
}

func newF32Out(p string) (*f32Out, error) {
	f, err := os.Create(p)
	if err != nil {
		return nil, err
	}
	return &f32Out{f: f, w: bufio.NewWriterSize(f, 1<<20)}, nil
}
func (o *f32Out) put(v float32) {
	binary.LittleEndian.PutUint32(o.buf[:], math.Float32bits(v))
	o.w.Write(o.buf[:])
	o.n++
}
func (o *f32Out) putU32(v uint32) {
	binary.LittleEndian.PutUint32(o.buf[:], v)
	o.w.Write(o.buf[:])
	o.n++
}
func (o *f32Out) close() error {
	err := o.w.Flush()
	if cerr := o.f.Close(); err == nil {
		err = cerr
	}
	return err
}

// mmapRO maps a file read-only. The pages live in the operating system's cache, not in this program's memory.
func mmapRO(p string) ([]byte, func(), error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	if st.Size() == 0 {
		return nil, func() {}, nil
	}
	b, err := syscall.Mmap(int(f.Fd()), 0, int(st.Size()), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return nil, nil, err
	}
	return b, func() { syscall.Munmap(b) }, nil
}

func f32At(m []byte, i int64) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(m[4*i:]))
}

// lineReader reads a text file line by line without holding more than one line
func eachLine(p string, fn func(line []byte) error) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		if err := fn(sc.Bytes()); err != nil {
			return err
		}
	}
	return sc.Err()
}

func fieldsOf(line []byte, dst [][]byte) [][]byte {
	dst = dst[:0]
	i := 0
	for i < len(line) {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t' || line[i] == '\r') {
			i++
		}
		j := i
		for j < len(line) && line[j] != ' ' && line[j] != '\t' && line[j] != '\r' {
			j++
		}
		if j > i {
			dst = append(dst, line[i:j])
		}
		i = j
	}
	return dst
}

func num32(b []byte) float32 {
	v, _ := strconv.ParseFloat(string(b), 32)
	return float32(v)
}

// bounds of a model and the move that makes it y-up and puts it on the ground in the middle (drone models are wide and flat, so if the smallest extent
// is z, as in the .obj files of OpenDroneMap, z is taken as the height)
type bounds struct {
	mn, mx [3]float64
	any    bool
}

func (b *bounds) add(x, y, z float64) {
	p := [3]float64{x, y, z}
	if !b.any {
		b.mn, b.mx, b.any = p, p, true
		return
	}
	for k := 0; k < 3; k++ {
		b.mn[k], b.mx[k] = math.Min(b.mn[k], p[k]), math.Max(b.mx[k], p[k])
	}
}

type placer struct {
	zUp        bool
	cx, cy, cz float64
	outMin     [3]float64
	outMax     [3]float64
}

func newPlacer(b bounds) *placer {
	ex, ey, ez := b.mx[0]-b.mn[0], b.mx[1]-b.mn[1], b.mx[2]-b.mn[2]
	p := &placer{zUp: ez < ex && ez < ey && ez < 0.7*math.Min(ex, ey)}
	if p.zUp { // (x, y, z) becomes (x, z, -y)
		p.cx, p.cy, p.cz = (b.mn[0]+b.mx[0])/2, b.mn[2], -(b.mn[1]+b.mx[1])/2
		p.outMin = [3]float64{-ex / 2, 0, -ey / 2}
		p.outMax = [3]float64{ex / 2, ez, ey / 2}
	} else {
		p.cx, p.cy, p.cz = (b.mn[0]+b.mx[0])/2, b.mn[1], (b.mn[2]+b.mx[2])/2
		p.outMin = [3]float64{-ex / 2, 0, -ez / 2}
		p.outMax = [3]float64{ex / 2, ey, ez / 2}
	}
	return p
}
func (p *placer) pos(x, y, z float32) (float32, float32, float32) {
	if p.zUp {
		return float32(float64(x) - p.cx), float32(float64(z) - p.cy), float32(float64(-y) - p.cz)
	}
	return float32(float64(x) - p.cx), float32(float64(y) - p.cy), float32(float64(z) - p.cz)
}
func (p *placer) dir(x, y, z float32) (float32, float32, float32) {
	if p.zUp {
		return x, z, -y
	}
	return x, y, z
}

// ---- OBJ ----

type objMtl struct {
	tex string
	kd  [3]float32
}

func readMtls(files map[string]string) (map[string]*objMtl, error) {
	mtls := map[string]*objMtl{}
	for n, p := range files {
		if !strings.HasSuffix(n, ".mtl") {
			continue
		}
		var cur *objMtl
		var fb [][]byte
		if err := eachLine(p, func(line []byte) error {
			fb = fieldsOf(line, fb)
			if len(fb) < 2 {
				return nil
			}
			switch strings.ToLower(string(fb[0])) {
			case "newmtl":
				cur = &objMtl{kd: [3]float32{0.8, 0.8, 0.8}}
				mtls[string(bytes.Join(fb[1:], []byte(" ")))] = cur
			case "kd":
				if cur != nil && len(fb) >= 4 {
					for k := 0; k < 3; k++ {
						cur.kd[k] = num32(fb[1+k])
					}
				}
			case "map_kd":
				if cur != nil {
					cur.tex = baseName(string(fb[len(fb)-1]))
				}
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	return mtls, nil
}

type objBuilder struct {
	mat   string
	owner uint32 // which builder and which round of it the entries of the disk table belong to (see diskMap)
	gen   uint32
	pos   []float32
	uv    []float32
	nrm   []float32
	idx   []uint32
	noNrm int
}

// diskMap is the table that tells whether a point of an .obj (its point, picture position and normal numbers) was already made into a vertex of the
// piece being built, and which one. It is a hash table that lives in a file on disk, memory-mapped, so the operating system pages it in and out and
// this program holds none of it. A slot is 24 bytes: the three numbers, the owner (builder and round) and the vertex number; an owner of 0 is an
// empty slot. When a piece is written out its owner changes, which makes all its old entries invisible without clearing anything.
type diskMap struct {
	m    []byte
	mask uint64
	un   func()
	path string
}

const diskSlot = 24

func newDiskMap(path string, wanted int64) (*diskMap, error) {
	slots := uint64(1 << 16)
	for int64(slots) < wanted && slots < 1<<31 {
		slots <<= 1
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	err = f.Truncate(int64(slots) * diskSlot) // a sparse file: disk is only used where entries land
	if err == nil {
		var b []byte
		b, err = syscall.Mmap(int(f.Fd()), 0, int(slots)*diskSlot, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
		if err == nil {
			f.Close()
			return &diskMap{m: b, mask: slots - 1, un: func() { syscall.Munmap(b) }, path: path}, nil
		}
	}
	f.Close()
	os.Remove(path)
	return nil, err
}

func (d *diskMap) close() {
	d.un()
	os.Remove(d.path)
}

// getOrPut returns the vertex number stored for the key and true, or stores next and returns it with false
func (d *diskMap) getOrPut(vi, ti, ni int32, owner, next uint32) (uint32, bool) {
	h := uint64(uint32(vi))*0x9E3779B97F4A7C15 ^ uint64(uint32(ti))*0xC2B2AE3D27D4EB4F ^ uint64(uint32(ni))*0x165667B19E3779F9 ^ uint64(owner)*0x27D4EB2F165667C5
	h ^= h >> 29
	for i := h & d.mask; ; i = (i + 1) & d.mask {
		s := d.m[i*diskSlot : i*diskSlot+diskSlot]
		o := binary.LittleEndian.Uint32(s[12:])
		if o == 0 {
			binary.LittleEndian.PutUint32(s[0:], uint32(vi))
			binary.LittleEndian.PutUint32(s[4:], uint32(ti))
			binary.LittleEndian.PutUint32(s[8:], uint32(ni))
			binary.LittleEndian.PutUint32(s[12:], owner)
			binary.LittleEndian.PutUint32(s[16:], next)
			return next, false
		}
		if o == owner && int32(binary.LittleEndian.Uint32(s[0:])) == vi && int32(binary.LittleEndian.Uint32(s[4:])) == ti && int32(binary.LittleEndian.Uint32(s[8:])) == ni {
			return binary.LittleEndian.Uint32(s[16:]), true
		}
	}
}

func objToGLBFile(files map[string]string, dir, out string) error {
	objName := ""
	var objSize int64
	for n, p := range files {
		if strings.HasSuffix(n, ".obj") {
			if st, err := os.Stat(p); err == nil && (objName == "" || st.Size() > objSize) {
				objName, objSize = n, st.Size()
			}
		}
	}
	objPath := files[objName]
	mtls, err := readMtls(files)
	if err != nil {
		return err
	}
	// pass 1: the points go to files on disk, and the model is measured
	vF, err := newF32Out(filepath.Join(dir, "v.f32"))
	if err != nil {
		return err
	}
	tF, _ := newF32Out(filepath.Join(dir, "vt.f32"))
	nF, _ := newF32Out(filepath.Join(dir, "vn.f32"))
	var bb bounds
	var nv, nt, nn int64
	var fb [][]byte
	perr := eachLine(objPath, func(line []byte) error {
		if len(line) < 2 || line[0] == '#' {
			return nil
		}
		switch {
		case line[0] == 'v' && line[1] == ' ':
			fb = fieldsOf(line, fb)
			if len(fb) < 4 {
				return nil
			}
			if nv >= convMaxVertices {
				return fmt.Errorf("the model has too many points (more than %d)", convMaxVertices)
			}
			x, y, z := num32(fb[1]), num32(fb[2]), num32(fb[3])
			bb.add(float64(x), float64(y), float64(z))
			vF.put(x)
			vF.put(y)
			vF.put(z)
			nv++
		case line[0] == 'v' && line[1] == 't':
			fb = fieldsOf(line, fb)
			if len(fb) < 3 {
				return nil
			}
			tF.put(num32(fb[1]))
			tF.put(num32(fb[2]))
			nt++
		case line[0] == 'v' && line[1] == 'n':
			fb = fieldsOf(line, fb)
			if len(fb) < 4 {
				return nil
			}
			nF.put(num32(fb[1]))
			nF.put(num32(fb[2]))
			nF.put(num32(fb[3]))
			nn++
		}
		return nil
	})
	for _, o := range []*f32Out{vF, tF, nF} {
		if e := o.close(); perr == nil {
			perr = e
		}
	}
	if perr != nil {
		return perr
	}
	if nv == 0 {
		return fmt.Errorf("the .obj file has no points")
	}
	pl := newPlacer(bb)
	vM, unV, err := mmapRO(filepath.Join(dir, "v.f32"))
	if err != nil {
		return err
	}
	defer unV()
	tM, unT, err := mmapRO(filepath.Join(dir, "vt.f32"))
	if err != nil {
		return err
	}
	defer unT()
	nM, unN, err := mmapRO(filepath.Join(dir, "vn.f32"))
	if err != nil {
		return err
	}
	defer unN()

	// the table of points already made into vertices: a memory-mapped file on disk (at most one entry per corner of a face, and a corner takes at
	// least 2 characters of the file, so a table with as many slots as the file has bytes is never more than half full)
	dm, err := newDiskMap(filepath.Join(dir, "vmap.tab"), objSize)
	if err != nil {
		return fmt.Errorf("could not make room for the model on the server")
	}
	defer dm.close()

	// pass 2: the faces, written out in pieces
	bo, err := newBinOut(filepath.Join(dir, "obj.bin"))
	if err != nil {
		return err
	}
	var views, accs, images, textures, materials []any
	var meshPrims []any
	matIndex := map[string]int{}
	texIndex := map[string]int{}
	usedPics := map[string]bool{}
	var failure error
	matFor := func(name string) (int, bool) { // the material's number, and whether it has a picture
		if i, ok := matIndex[name]; ok {
			return i, materials[i].(map[string]any)["_tex"].(bool)
		}
		pbr := map[string]any{"metallicFactor": 0, "roughnessFactor": 1}
		hasTex := false
		kd := [3]float32{0.8, 0.8, 0.8}
		if m := mtls[name]; m != nil {
			kd = m.kd
			if m.tex != "" {
				tp, ok := files[m.tex]
				if !ok {
					failure = fmt.Errorf("the picture %q named in the .mtl file was not among the files you sent", m.tex)
					return 0, false
				}
				ti, seen := texIndex[m.tex]
				if !seen {
					usedPics[m.tex] = true
					if len(usedPics) > convMaxPictures {
						failure = fmt.Errorf("the model uses more than %d pictures", convMaxPictures)
						return 0, false
					}
					f, err := os.Open(tp)
					if err != nil {
						failure = err
						return 0, false
					}
					var hdr [4]byte
					f.ReadAt(hdr[:], 0)
					mime := "image/jpeg"
					if bytes.HasPrefix(hdr[:], []byte{0x89, 'P', 'N', 'G'}) {
						mime = "image/png"
					}
					bv, _, err := bo.view(&views, f, 0)
					f.Close()
					if err != nil {
						failure = err
						return 0, false
					}
					images = append(images, map[string]any{"bufferView": float64(bv), "mimeType": mime})
					textures = append(textures, map[string]any{"source": float64(len(images) - 1), "sampler": float64(0)})
					ti = len(textures) - 1
					texIndex[m.tex] = ti
				}
				pbr["baseColorTexture"] = map[string]any{"index": float64(ti)}
				hasTex = true
			}
		}
		if !hasTex {
			pbr["baseColorFactor"] = []float32{kd[0], kd[1], kd[2], 1}
		}
		materials = append(materials, map[string]any{"name": name, "pbrMetallicRoughness": pbr, "_tex": hasTex})
		matIndex[name] = len(materials) - 1
		return len(materials) - 1, hasTex
	}
	addAcc := func(data []float32, idx []uint32, typ string, count, comp, target int, mn, mx []float64) (int, error) {
		var b []byte
		if idx != nil {
			b = make([]byte, 4*len(idx))
			for i, v := range idx {
				binary.LittleEndian.PutUint32(b[4*i:], v)
			}
		} else {
			b = make([]byte, 4*len(data))
			for i, v := range data {
				binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(v))
			}
		}
		bv, _, err := bo.view(&views, bytes.NewReader(b), target)
		if err != nil {
			return 0, err
		}
		a := map[string]any{"bufferView": float64(bv), "componentType": float64(comp), "count": float64(count), "type": typ}
		if mn != nil {
			a["min"], a["max"] = mn, mx
		}
		accs = append(accs, a)
		return len(accs) - 1, nil
	}
	builders := map[string]*objBuilder{}
	var order []string
	totalVerts := 0
	flush := func(b *objBuilder) error {
		if len(b.idx) == 0 {
			return nil
		}
		mi, hasTex := matFor(b.mat)
		if failure != nil {
			return failure
		}
		mn, mx := []float64{1e30, 1e30, 1e30}, []float64{-1e30, -1e30, -1e30}
		for i := 0; i+2 < len(b.pos); i += 3 {
			for k := 0; k < 3; k++ {
				v := float64(b.pos[i+k])
				mn[k], mx[k] = math.Min(mn[k], v), math.Max(mx[k], v)
			}
		}
		attrs := map[string]any{}
		a, err := addAcc(b.pos, nil, "VEC3", len(b.pos)/3, 5126, 34962, mn, mx)
		if err != nil {
			return err
		}
		attrs["POSITION"] = float64(a)
		if b.noNrm == 0 {
			if a, err = addAcc(b.nrm, nil, "VEC3", len(b.nrm)/3, 5126, 34962, nil, nil); err != nil {
				return err
			}
			attrs["NORMAL"] = float64(a)
		}
		if hasTex {
			if a, err = addAcc(b.uv, nil, "VEC2", len(b.uv)/2, 5126, 34962, nil, nil); err != nil {
				return err
			}
			attrs["TEXCOORD_0"] = float64(a)
		}
		ia, err := addAcc(nil, b.idx, "SCALAR", len(b.idx), 5125, 34963, nil, nil)
		if err != nil {
			return err
		}
		meshPrims = append(meshPrims, map[string]any{"attributes": attrs, "indices": float64(ia), "material": float64(mi)})
		totalVerts -= len(b.pos) / 3
		b.gen++
		b.owner = b.owner&0xFFFF0000 | b.gen&0xFFFF
		if b.owner&0xFFFF == 0 {
			b.owner |= 1
		}
		b.pos, b.uv, b.nrm, b.idx, b.noNrm = b.pos[:0], b.uv[:0], b.nrm[:0], b.idx[:0], 0
		return nil
	}
	flushAll := func() error {
		for _, n := range order {
			if err := flush(builders[n]); err != nil {
				return err
			}
		}
		return nil
	}
	var cvv, cvt, cvn int64 // points counted so far (relative numbers in faces count back from these)
	cur := ""
	tri := 0
	ref := func(s []byte, n int64) int {
		if len(s) == 0 {
			return -1
		}
		i, err := strconv.Atoi(string(s))
		if err != nil {
			return -2
		}
		if i < 0 {
			i = int(n) + i + 1
		}
		if i < 1 || int64(i) > n {
			return -2
		}
		return i - 1
	}
	var slash [][]byte
	perr = eachLine(objPath, func(line []byte) error {
		if len(line) < 2 || line[0] == '#' {
			return nil
		}
		if line[0] == 'v' {
			switch line[1] {
			case ' ':
				cvv++
			case 't':
				cvt++
			case 'n':
				cvn++
			}
			return nil
		}
		fb = fieldsOf(line, fb)
		switch string(fb[0]) {
		case "usemtl":
			cur = string(bytes.Join(fb[1:], []byte(" ")))
		case "f":
			if len(fb) < 4 {
				return nil
			}
			b := builders[cur]
			if b == nil {
				b = &objBuilder{mat: cur, gen: 1, owner: uint32(len(order)+1)<<16 | 1}
				builders[cur] = b
				order = append(order, cur)
			}
			ids := make([]uint32, 0, len(fb)-1)
			for _, tok := range fb[1:] {
				slash = slash[:0]
				start := 0
				for i := 0; i <= len(tok); i++ {
					if i == len(tok) || tok[i] == '/' {
						slash = append(slash, tok[start:i])
						start = i + 1
					}
				}
				vi := ref(slash[0], cvv)
				ti, ni := -1, -1
				if len(slash) > 1 {
					ti = ref(slash[1], cvt)
				}
				if len(slash) > 2 {
					ni = ref(slash[2], cvn)
				}
				if vi < 0 || ti == -2 || ni == -2 {
					return fmt.Errorf("a face in the .obj refers to a point that does not exist")
				}
				id, ok := dm.getOrPut(int32(vi), int32(ti), int32(ni), b.owner, uint32(len(b.pos)/3))
				if !ok {
					x, y, z := pl.pos(f32At(vM, int64(vi)*3), f32At(vM, int64(vi)*3+1), f32At(vM, int64(vi)*3+2))
					b.pos = append(b.pos, x, y, z)
					if ti >= 0 {
						b.uv = append(b.uv, f32At(tM, int64(ti)*2), 1-f32At(tM, int64(ti)*2+1)) // OBJ counts v from the bottom, glTF from the top
					} else {
						b.uv = append(b.uv, 0, 0)
					}
					if ni >= 0 {
						x, y, z := pl.dir(f32At(nM, int64(ni)*3), f32At(nM, int64(ni)*3+1), f32At(nM, int64(ni)*3+2))
						b.nrm = append(b.nrm, x, y, z)
					} else {
						b.nrm = append(b.nrm, 0, 1, 0)
						b.noNrm++
					}
					totalVerts++
				}
				ids = append(ids, id)
			}
			for k := 1; k+1 < len(ids); k++ {
				b.idx = append(b.idx, ids[0], ids[k], ids[k+1])
				tri++
			}
			if tri > convMaxTriangles {
				return fmt.Errorf("the model has too many triangles (more than %d); please reduce it", convMaxTriangles)
			}
			if totalVerts >= convFlushVerts {
				return flushAll()
			}
		}
		return nil
	})
	if perr == nil {
		perr = flushAll()
	}
	if perr == nil && failure != nil {
		perr = failure
	}
	if cerr := bo.close(); perr == nil {
		perr = cerr
	}
	if perr != nil {
		return perr
	}
	if len(meshPrims) == 0 {
		return fmt.Errorf("the .obj file has no faces")
	}
	for _, m := range materials {
		delete(m.(map[string]any), "_tex")
	}
	doc := map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "flowsearch converter"},
		"scene": 0, "scenes": []any{map[string]any{"nodes": []int{0}}}, "nodes": []any{map[string]any{"mesh": 0}},
		"meshes":      []any{map[string]any{"primitives": meshPrims}},
		"materials":   materials,
		"samplers":    []any{map[string]any{"magFilter": 9729, "minFilter": 9729, "wrapS": 33071, "wrapT": 33071}},
		"bufferViews": views, "accessors": accs,
	}
	if len(images) > 0 {
		doc["images"], doc["textures"] = images, textures
	}
	defer os.Remove(filepath.Join(dir, "obj.bin"))
	return writeGLB(out, doc, filepath.Join(dir, "obj.bin"))
}

// ---- a mesh that is one block of points and triangles (PLY, STL): the points and triangles are written out as they are read ----

type flatMesh struct {
	pos, nrm, col, idx *f32Out
	hasN, hasC         bool
	nv                 int64
}

func newFlatMesh(dir string, hasN, hasC bool) (*flatMesh, error) {
	m := &flatMesh{hasN: hasN, hasC: hasC}
	var err error
	if m.pos, err = newF32Out(filepath.Join(dir, "m.pos")); err != nil {
		return nil, err
	}
	if m.idx, err = newF32Out(filepath.Join(dir, "m.idx")); err != nil {
		return nil, err
	}
	if hasN {
		if m.nrm, err = newF32Out(filepath.Join(dir, "m.nrm")); err != nil {
			return nil, err
		}
	}
	if hasC {
		if m.col, err = newF32Out(filepath.Join(dir, "m.col")); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (m *flatMesh) finish(dir, out string, pl *placer) error {
	for _, o := range []*f32Out{m.pos, m.nrm, m.col, m.idx} {
		if o != nil {
			if err := o.close(); err != nil {
				return err
			}
		}
	}
	nTri := m.idx.n / 3
	if nTri == 0 {
		return fmt.Errorf("this file has no faces (it is a point cloud); please make a mesh first")
	}
	bo, err := newBinOut(filepath.Join(dir, "flat.bin"))
	if err != nil {
		return err
	}
	var views, accs []any
	attrs := map[string]any{}
	add := func(file, typ string, comps int64, target, comp int, mn, mx []float64) (int, error) {
		f, err := os.Open(filepath.Join(dir, file))
		if err != nil {
			return 0, err
		}
		defer f.Close()
		bv, n, err := bo.view(&views, f, target)
		if err != nil {
			return 0, err
		}
		a := map[string]any{"bufferView": float64(bv), "componentType": float64(comp), "count": float64(n / 4 / comps), "type": typ}
		if mn != nil {
			a["min"], a["max"] = mn, mx
		}
		accs = append(accs, a)
		return len(accs) - 1, nil
	}
	a, err := add("m.pos", "VEC3", 3, 34962, 5126, pl.outMin[:], pl.outMax[:])
	if err != nil {
		bo.close()
		return err
	}
	attrs["POSITION"] = float64(a)
	if m.hasN {
		if a, err = add("m.nrm", "VEC3", 3, 34962, 5126, nil, nil); err != nil {
			bo.close()
			return err
		}
		attrs["NORMAL"] = float64(a)
	}
	if m.hasC {
		if a, err = add("m.col", "VEC3", 3, 34962, 5126, nil, nil); err != nil {
			bo.close()
			return err
		}
		attrs["COLOR_0"] = float64(a)
	}
	ia, err := add("m.idx", "SCALAR", 1, 34963, 5125, nil, nil)
	if err != nil {
		bo.close()
		return err
	}
	if err := bo.close(); err != nil {
		return err
	}
	defer os.Remove(filepath.Join(dir, "flat.bin"))
	base := []float32{0.8, 0.8, 0.8, 1}
	if m.hasC {
		base = []float32{1, 1, 1, 1}
	}
	doc := map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "flowsearch converter"},
		"scene": 0, "scenes": []any{map[string]any{"nodes": []int{0}}}, "nodes": []any{map[string]any{"mesh": 0}},
		"meshes":      []any{map[string]any{"primitives": []any{map[string]any{"attributes": attrs, "indices": float64(ia), "material": float64(0)}}}},
		"materials":   []any{map[string]any{"name": "mesh", "pbrMetallicRoughness": map[string]any{"baseColorFactor": base, "metallicFactor": 0, "roughnessFactor": 1}}},
		"bufferViews": views, "accessors": accs,
	}
	return writeGLB(out, doc, filepath.Join(dir, "flat.bin"))
}

// ---- STL ----

func stlToGLBFile(src, dir, out string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	st, _ := f.Stat()
	var head [84]byte
	f.ReadAt(head[:], 0)
	nBin := int64(binary.LittleEndian.Uint32(head[80:]))
	binary_ := st.Size() >= 84 && 84+50*nBin == st.Size()
	if !binary_ && !bytes.HasPrefix(bytes.TrimSpace(head[:80]), []byte("solid")) {
		return fmt.Errorf("this is not a valid .stl file")
	}
	// a triangle at a time: fn gets its three corners
	each := func(fn func(a, b, c [3]float32)) error {
		if binary_ {
			if nBin > convMaxTriangles {
				return fmt.Errorf("the model has too many triangles")
			}
			br := bufio.NewReaderSize(io.NewSectionReader(f, 84, st.Size()-84), 1<<20)
			var rec [50]byte
			g := func(o int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(rec[o:])) }
			for i := int64(0); i < nBin; i++ {
				if _, err := io.ReadFull(br, rec[:]); err != nil {
					return fmt.Errorf("the .stl file is cut off")
				}
				fn([3]float32{g(12), g(16), g(20)}, [3]float32{g(24), g(28), g(32)}, [3]float32{g(36), g(40), g(44)})
			}
			return nil
		}
		var vs [][3]float32
		var fb [][]byte
		count := 0
		return eachLine(src, func(line []byte) error {
			fb = fieldsOf(line, fb)
			if len(fb) == 4 && string(fb[0]) == "vertex" {
				vs = append(vs, [3]float32{num32(fb[1]), num32(fb[2]), num32(fb[3])})
				if len(vs) == 3 {
					fn(vs[0], vs[1], vs[2])
					vs = vs[:0]
					count++
					if count > convMaxTriangles {
						return fmt.Errorf("the model has too many triangles")
					}
				}
			}
			return nil
		})
	}
	var bb bounds
	n := 0
	if err := each(func(a, b, c [3]float32) {
		for _, v := range [][3]float32{a, b, c} {
			bb.add(float64(v[0]), float64(v[1]), float64(v[2]))
		}
		n++
	}); err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("this is not a valid .stl file")
	}
	pl := newPlacer(bb)
	m, err := newFlatMesh(dir, true, false)
	if err != nil {
		return err
	}
	if err := each(func(a, b, c [3]float32) {
		var p [3][3]float32
		for i, v := range [][3]float32{a, b, c} {
			p[i][0], p[i][1], p[i][2] = pl.pos(v[0], v[1], v[2])
		}
		u := [3]float32{p[1][0] - p[0][0], p[1][1] - p[0][1], p[1][2] - p[0][2]}
		w := [3]float32{p[2][0] - p[0][0], p[2][1] - p[0][1], p[2][2] - p[0][2]}
		nx, ny, nz := u[1]*w[2]-u[2]*w[1], u[2]*w[0]-u[0]*w[2], u[0]*w[1]-u[1]*w[0]
		if l := float32(math.Sqrt(float64(nx*nx + ny*ny + nz*nz))); l > 0 {
			nx, ny, nz = nx/l, ny/l, nz/l
		}
		for i := 0; i < 3; i++ {
			m.pos.put(p[i][0])
			m.pos.put(p[i][1])
			m.pos.put(p[i][2])
			m.nrm.put(nx)
			m.nrm.put(ny)
			m.nrm.put(nz)
			m.idx.putU32(uint32(m.nv))
			m.nv++
		}
	}); err != nil {
		return err
	}
	return m.finish(dir, out, pl)
}

// ---- PLY ----

type plyProp struct {
	name, typ, countTyp string
	list                bool
}
type plyElem struct {
	name  string
	count int64
	props []plyProp
}

var plySize = map[string]int{"char": 1, "int8": 1, "uchar": 1, "uint8": 1, "short": 2, "int16": 2, "ushort": 2, "uint16": 2, "int": 4, "int32": 4, "uint": 4, "uint32": 4, "float": 4, "float32": 4, "double": 8, "float64": 8}

type plyReader struct {
	br    *bufio.Reader
	ascii bool
	order binary.ByteOrder
	b8    [8]byte
}

func (r *plyReader) word() (string, error) {
	var sb []byte
	for {
		c, err := r.br.ReadByte()
		if err != nil {
			if len(sb) > 0 {
				return string(sb), nil
			}
			return "", fmt.Errorf("the .ply file is cut off")
		}
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			if len(sb) > 0 {
				return string(sb), nil
			}
			continue
		}
		sb = append(sb, c)
		if len(sb) > 64 {
			return "", fmt.Errorf("the .ply file is not valid")
		}
	}
}

func (r *plyReader) num(typ string) (float64, error) {
	if r.ascii {
		w, err := r.word()
		if err != nil {
			return 0, err
		}
		v, err := strconv.ParseFloat(w, 64)
		return v, err
	}
	sz, ok := plySize[typ]
	if !ok {
		return 0, fmt.Errorf("the .ply file has an unknown type")
	}
	d := r.b8[:sz]
	if _, err := io.ReadFull(r.br, d); err != nil {
		return 0, fmt.Errorf("the .ply file is cut off")
	}
	switch typ {
	case "char", "int8":
		return float64(int8(d[0])), nil
	case "uchar", "uint8":
		return float64(d[0]), nil
	case "short", "int16":
		return float64(int16(r.order.Uint16(d))), nil
	case "ushort", "uint16":
		return float64(r.order.Uint16(d)), nil
	case "int", "int32":
		return float64(int32(r.order.Uint32(d))), nil
	case "uint", "uint32":
		return float64(r.order.Uint32(d)), nil
	case "float", "float32":
		return float64(math.Float32frombits(r.order.Uint32(d))), nil
	}
	return math.Float64frombits(r.order.Uint64(d)), nil
}

func plyOpen(p string) (*os.File, *plyReader, []*plyElem, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, nil, err
	}
	br := bufio.NewReaderSize(f, 1<<20)
	r := &plyReader{br: br, order: binary.LittleEndian}
	var elems []*plyElem
	format := ""
	first := true
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			f.Close()
			return nil, nil, nil, fmt.Errorf("this is not a valid .ply file")
		}
		fs := strings.Fields(line)
		if first {
			first = false
			if len(fs) == 0 || fs[0] != "ply" {
				f.Close()
				return nil, nil, nil, fmt.Errorf("this is not a valid .ply file")
			}
			continue
		}
		if len(fs) == 0 {
			continue
		}
		switch fs[0] {
		case "format":
			if len(fs) > 1 {
				format = fs[1]
			}
		case "element":
			if len(fs) < 3 {
				f.Close()
				return nil, nil, nil, fmt.Errorf("the .ply header is broken")
			}
			n, _ := strconv.ParseInt(fs[2], 10, 64)
			elems = append(elems, &plyElem{name: fs[1], count: n})
		case "property":
			if len(elems) == 0 {
				continue
			}
			e := elems[len(elems)-1]
			if len(fs) >= 5 && fs[1] == "list" {
				e.props = append(e.props, plyProp{name: fs[4], typ: fs[3], countTyp: fs[2], list: true})
			} else if len(fs) >= 3 {
				e.props = append(e.props, plyProp{name: fs[2], typ: fs[1]})
			}
		}
		if fs[0] == "end_header" {
			break
		}
	}
	switch format {
	case "ascii":
		r.ascii = true
	case "binary_big_endian":
		r.order = binary.BigEndian
	case "binary_little_endian":
	default:
		f.Close()
		return nil, nil, nil, fmt.Errorf("this .ply format (%s) is not supported", format)
	}
	return f, r, elems, nil
}

// plyWalk reads the elements in order. For the vertex element it calls onVertex with the values of x, y, z, nx, ny, nz, red, green, blue (NaN if absent); for
// the face element it calls onFace with the corner numbers of each face; any other element is read and dropped.
func plyWalk(p string, stopAfterVertex bool, onVertex func(v *[9]float64) error, onFace func(ids []uint32) error) (hasN, hasC bool, nv int64, err error) {
	f, r, elems, err := plyOpen(p)
	if err != nil {
		return false, false, 0, err
	}
	defer f.Close()
	slot := map[string]int{"x": 0, "y": 1, "z": 2, "nx": 3, "ny": 4, "nz": 5, "red": 6, "green": 7, "blue": 8, "r": 6, "g": 7, "b": 8}
	for _, e := range elems {
		if e.name == "vertex" {
			if e.count > convMaxVertices {
				return false, false, 0, fmt.Errorf("the model has too many points")
			}
			have := map[int]bool{}
			for _, pr := range e.props {
				if s, ok := slot[pr.name]; ok && !pr.list {
					have[s] = true
				}
			}
			if !have[0] || !have[1] || !have[2] {
				return false, false, 0, fmt.Errorf("the .ply file has no x, y, z points")
			}
			hasN, hasC = have[3] && have[4] && have[5], have[6] && have[7] && have[8]
			nv = e.count
		}
		for i := int64(0); i < e.count; i++ {
			var v [9]float64
			for k := range v {
				v[k] = math.NaN()
			}
			var ids []uint32
			for _, pr := range e.props {
				if pr.list {
					cnt, err := r.num(pr.countTyp)
					if err != nil {
						return false, false, 0, err
					}
					if cnt < 0 || cnt > 1000 {
						return false, false, 0, fmt.Errorf("the .ply file has a broken face")
					}
					for k := 0; k < int(cnt); k++ {
						x, err := r.num(pr.typ)
						if err != nil {
							return false, false, 0, err
						}
						if e.name == "face" && (pr.name == "vertex_indices" || pr.name == "vertex_index") {
							ids = append(ids, uint32(x))
						}
					}
					continue
				}
				x, err := r.num(pr.typ)
				if err != nil {
					return false, false, 0, err
				}
				if e.name == "vertex" {
					if s, ok := slot[pr.name]; ok {
						v[s] = x
					}
				}
			}
			if e.name == "vertex" && onVertex != nil {
				if err := onVertex(&v); err != nil {
					return false, false, 0, err
				}
			}
			if e.name == "face" && onFace != nil {
				if err := onFace(ids); err != nil {
					return false, false, 0, err
				}
			}
		}
		if e.name == "vertex" && stopAfterVertex {
			break
		}
	}
	return hasN, hasC, nv, nil
}

func plyToGLBFile(src, dir, out string) error {
	var bb bounds
	hasN, hasC, nv, err := plyWalk(src, true, func(v *[9]float64) error { bb.add(v[0], v[1], v[2]); return nil }, nil)
	if err != nil {
		return err
	}
	if nv == 0 {
		return fmt.Errorf("the .ply file has no points")
	}
	pl := newPlacer(bb)
	m, err := newFlatMesh(dir, hasN, hasC)
	if err != nil {
		return err
	}
	tris := 0
	_, _, _, err = plyWalk(src, false, func(v *[9]float64) error {
		x, y, z := pl.pos(float32(v[0]), float32(v[1]), float32(v[2]))
		m.pos.put(x)
		m.pos.put(y)
		m.pos.put(z)
		if hasN {
			x, y, z := pl.dir(float32(v[3]), float32(v[4]), float32(v[5]))
			m.nrm.put(x)
			m.nrm.put(y)
			m.nrm.put(z)
		}
		if hasC {
			m.col.put(float32(v[6] / 255))
			m.col.put(float32(v[7] / 255))
			m.col.put(float32(v[8] / 255))
		}
		return nil
	}, func(ids []uint32) error {
		for k := 1; k+1 < len(ids); k++ {
			for _, id := range []uint32{ids[0], ids[k], ids[k+1]} {
				if int64(id) >= nv {
					return fmt.Errorf("a face in the .ply refers to a point that does not exist")
				}
				m.idx.putU32(id)
			}
			tris++
			if tris > convMaxTriangles {
				return fmt.Errorf("the model has too many triangles")
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return m.finish(dir, out, pl)
}

// ---- glTF in several files: the buffers and pictures are copied from file to file ----

func gltfToGLBFile(files map[string]string, name, dir, out string) error {
	gp := files[name]
	if st, err := os.Stat(gp); err != nil || st.Size() > convMaxSmallFile {
		return fmt.Errorf("the .gltf description is too large")
	}
	raw, err := os.ReadFile(gp)
	if err != nil {
		return err
	}
	var doc map[string]any
	if json.Unmarshal(raw, &doc) != nil {
		return fmt.Errorf("the .gltf file is broken")
	}
	bo, err := newBinOut(filepath.Join(dir, "gltf.bin"))
	if err != nil {
		return err
	}
	defer os.Remove(filepath.Join(dir, "gltf.bin"))
	open := func(uri string) (io.ReadCloser, error) {
		if strings.HasPrefix(uri, "data:") {
			i := strings.Index(uri, ",")
			if i < 0 || !strings.Contains(uri[:i], "base64") || len(uri) > 6<<20 {
				return nil, fmt.Errorf("the .gltf has an embedded picture or buffer that is too large: please send separate .bin and picture files")
			}
			b, err := base64.StdEncoding.DecodeString(uri[i+1:])
			return io.NopCloser(bytes.NewReader(b)), err
		}
		if strings.Contains(uri, "://") {
			return nil, fmt.Errorf("the .gltf links to the web (%s): all files must be sent with it", uri)
		}
		u, e := url.PathUnescape(uri)
		if e != nil {
			u = uri
		}
		p, ok := files[baseName(u)]
		if !ok {
			return nil, fmt.Errorf("the file %q named in the .gltf was not among the files you sent", uri)
		}
		return os.Open(p)
	}
	bufs, _ := doc["buffers"].([]any)
	base := make([]int64, len(bufs))
	for i, bv := range bufs {
		m, _ := bv.(map[string]any)
		uri, _ := m["uri"].(string)
		if uri == "" {
			bo.close()
			return fmt.Errorf("a buffer of the .gltf has no file")
		}
		rc, err := open(uri)
		if err != nil {
			bo.close()
			return err
		}
		bo.pad()
		base[i] = bo.n
		_, err = io.Copy(bo, rc)
		rc.Close()
		if err != nil {
			bo.close()
			return err
		}
	}
	views, _ := doc["bufferViews"].([]any)
	for _, vv := range views {
		v, _ := vv.(map[string]any)
		bi := jnum(v["buffer"])
		if bi < 0 || bi >= len(base) {
			bo.close()
			return fmt.Errorf("the .gltf refers to a buffer that does not exist")
		}
		v["byteOffset"] = float64(int64(jnum(v["byteOffset"])) + base[bi])
		v["buffer"] = float64(0)
	}
	images, _ := doc["images"].([]any)
	if len(images) > convMaxPictures {
		bo.close()
		return fmt.Errorf("the model uses %d pictures; at most %d are allowed", len(images), convMaxPictures)
	}
	for _, iv := range images {
		im, _ := iv.(map[string]any)
		uri, _ := im["uri"].(string)
		if uri == "" {
			continue
		}
		rc, err := open(uri)
		if err != nil {
			bo.close()
			return err
		}
		var hdr [4]byte
		br := bufio.NewReader(rc)
		hb, _ := br.Peek(4)
		copy(hdr[:], hb)
		bv, _, err := bo.view(&views, br, 0)
		rc.Close()
		if err != nil {
			bo.close()
			return err
		}
		im["bufferView"] = float64(bv)
		delete(im, "uri")
		if bytes.HasPrefix(hdr[:], []byte{0x89, 'P', 'N', 'G'}) {
			im["mimeType"] = "image/png"
		} else {
			im["mimeType"] = "image/jpeg"
		}
	}
	doc["bufferViews"] = views
	if err := bo.close(); err != nil {
		return err
	}
	return writeGLB(out, doc, filepath.Join(dir, "gltf.bin"))
}
