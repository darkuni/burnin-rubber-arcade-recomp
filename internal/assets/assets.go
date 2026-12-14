// Package assets loads the Burnin' Rubber ROM set (MAME "brubber" layout)
// from a zip file or a folder. Nothing of Data East's is bundled with the
// program.
package assets

import (
	"archive/zip"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ROMs holds every region the board needs.
type ROMs struct {
	Main  []byte // 0x4000 program, $c000-$ffff
	Sound []byte // 0x1000 sound program, $e000 (mirrored at $f000)
	GFX1  []byte // 0x6000 characters and sprites, 3 planes
	GFX2  []byte // 0x2000 road tiles
}

type part struct {
	name   string
	region *[]byte
	offset int
	size   int
	crc    uint32
	alt    []string
}

// MissingError lists the ROM files that could not be found.
type MissingError struct{ Missing []string }

func (e *MissingError) Error() string {
	return "missing ROM files: " + strings.Join(e.Missing, ", ")
}

func (r *ROMs) parts() []part {
	return []part{
		{"brubber.12c", &r.Main, 0x0000, 0x2000, 0xb5279c70, nil},
		{"brubber.12d", &r.Main, 0x2000, 0x2000, 0xb2ce51f5, nil},
		{"bnj6c.bin", &r.Sound, 0x0000, 0x1000, 0x8c02f662, nil},
		{"bnj4e.bin", &r.GFX1, 0x0000, 0x2000, 0xb864d082, nil},
		{"bnj4f.bin", &r.GFX1, 0x2000, 0x2000, 0x6c31d77a, nil},
		{"bnj4h.bin", &r.GFX1, 0x4000, 0x2000, 0x5824e6fb, nil},
		{"bnj10e.bin", &r.GFX2, 0x0000, 0x1000, 0xf4e9eb49, nil},
		{"bnj10f.bin", &r.GFX2, 0x1000, 0x1000, 0xa9ffacb4, nil},
	}
}

// Load reads the ROM set from one or more zip files or folders. Files are
// matched by CRC first (so renamed dumps work) and by name second.
func Load(paths ...string) (*ROMs, error) {
	files := map[string][]byte{}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if st.IsDir() {
			ents, _ := os.ReadDir(p)
			for _, e := range ents {
				if e.IsDir() {
					continue
				}
				if d, err := os.ReadFile(filepath.Join(p, e.Name())); err == nil && len(d) <= 0x10000 {
					files[strings.ToLower(e.Name())] = d
				}
			}
			continue
		}
		zr, err := zip.OpenReader(p)
		if err != nil {
			continue
		}
		for _, f := range zr.File {
			if f.UncompressedSize64 > 0x10000 {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			d, err := io.ReadAll(rc)
			rc.Close()
			if err == nil {
				files[strings.ToLower(filepath.Base(f.Name))] = d
			}
		}
		zr.Close()
	}
	byCRC := map[uint32][]byte{}
	for _, d := range files {
		byCRC[crc32.ChecksumIEEE(d)] = d
	}
	r := &ROMs{
		Main: make([]byte, 0x4000), Sound: make([]byte, 0x1000),
		GFX1: make([]byte, 0x6000), GFX2: make([]byte, 0x2000),
	}
	var missing []string
	for _, p := range r.parts() {
		d, ok := byCRC[p.crc]
		if !ok {
			for _, n := range append([]string{p.name}, p.alt...) {
				if x, ok2 := files[n]; ok2 && len(x) == p.size {
					d, ok = x, true
					break
				}
			}
		}
		if !ok || len(d) != p.size {
			missing = append(missing, p.name)
			continue
		}
		copy((*p.region)[p.offset:], d)
	}
	if len(missing) > 0 {
		return nil, &MissingError{missing}
	}
	return r, nil
}
