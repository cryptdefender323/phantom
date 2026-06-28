package extension


import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"log"
)

func makeWasmMemFS(memFS map[string][]byte) fs.FS {
	root := "/"
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "/"
	}
	if vol := filepath.VolumeName(cwd); vol != "" {
		root = vol
	}
	log.Printf("[wasm ext] local filesystem root: %s", root)
	for key := range memFS {
		log.Printf("[wasm ext] memfs file: %s (%d bytes)", key, len(memFS[key]))
	}

	return WasmMemoryFS{memFS: memFS, localFS: os.DirFS(root)}
}

type WasmMemoryFS struct {
	memFS   map[string][]byte
	tree    *MemFSNode
	localFS fs.FS
}

func (w WasmMemoryFS) getTree() *MemFSNode {
	if w.tree == nil {

		log.Printf("[memfs] building fs tree ...")

		w.tree = &MemFSNode{fullName: "", isDir: true, Subdirs: map[string]*MemFSNode{}}
		for key := range w.memFS {
			dirPath := path.Dir(key)
			if dirPath == "." {
				dirPath = "/"
			}

			segs := strings.Split(strings.TrimPrefix(dirPath, "/"), "/")
			if len(segs) == 1 && segs[0] == "" {
				segs = []string{}
			}

			log.Printf("[memfs] adding dir tree segments: %s", segs)

			w.tree.Insert(segs, &MemFSNode{fullName: key, BaseName: path.Base(key), isDir: false})
		}
	}
	return w.tree
}

func (w WasmMemoryFS) Open(name string) (fs.File, error) {

	name = strings.TrimPrefix(name, "/")

	log.Printf("[memfs] open '%s'", name)

	if w.isMemFSPath(name) {
		name = w.memFSPath(name)

		log.Printf("[memfs] in memory path >> '%s'", name)

		if data, ok := w.memFS[name]; ok {
			buf := bytes.NewBuffer(data)
			return MemFSNode{fullName: name, isDir: false, data: buf}, nil
		}

		segs := strings.Split(strings.TrimPrefix(name, "/"), "/")
		if len(segs) == 1 && segs[0] == "" {
			segs = []string{}
		}
		if w.getTree().Exists(segs) {

			log.Printf("[memfs] get node of directory '%s'", name)

			dirNode := w.getTree().GetNode(segs)
			if dirNode != nil {
				return *dirNode, nil
			}
		}

		log.Printf("[memfs] path '%s' not found in memory", name)
		return nil, fs.ErrPermission
	}
	return w.localFS.Open(name)
}

func (w WasmMemoryFS) memFSPath(name string) string {
	return strings.TrimPrefix(strings.TrimPrefix(name, "memfs"), "/")
}

func (w WasmMemoryFS) isMemFSPath(name string) bool {
	if strings.HasPrefix(name, "memfs/") || name == "memfs" {
		return true
	}
	return false
}

type MemFSNode struct {
	fullName string
	BaseName string
	data     *bytes.Buffer
	isDir    bool

	parent    *MemFSNode
	Subdirs   map[string]*MemFSNode
	FileNodes map[string]*MemFSNode
}

func (m *MemFSNode) Exists(segs []string) bool {
	log.Printf("[memfs] exists -> %v", segs)

	if len(segs) == 0 {
		return true
	}
	if len(segs) == 1 {
		if m.HasSubdir(segs[0]) {
			return true
		}
		if _, ok := m.FileNodes[segs[0]]; ok {
			return true
		}
	}
	if m.HasSubdir(segs[0]) {
		return m.Subdirs[segs[0]].Exists(segs[1:])
	}
	return false
}

func (m *MemFSNode) GetNode(segs []string) *MemFSNode {
	if len(segs) == 0 {
		return m
	}
	if m.HasSubdir(segs[0]) {
		return m.Subdirs[segs[0]].GetNode(segs[1:])
	}
	return nil
}

func (m *MemFSNode) HasSubdir(name string) bool {
	_, ok := m.Subdirs[name]
	return ok
}

func (m *MemFSNode) Insert(segs []string, fileNode *MemFSNode) {
	if len(segs) == 0 {
		if m.FileNodes == nil {
			m.FileNodes = map[string]*MemFSNode{}
		}
		m.FileNodes[fileNode.Name()] = fileNode
		return
	}
	if !m.HasSubdir(segs[0]) {
		parentSegs := m.ParentSegs([]string{segs[0]})
		newDir := &MemFSNode{
			fullName: "/" + strings.Join(parentSegs, "/"),
			BaseName: segs[0],
			parent:   m,
			isDir:    true,
			Subdirs:  map[string]*MemFSNode{},
		}
		m.Subdirs[segs[0]] = newDir

		log.Printf("[memfs] inserted dir (%s): '%s'", segs[0], newDir.fullName)

		newDir.Insert(segs[1:], fileNode)
	}
}

func (m *MemFSNode) ParentSegs(segs []string) []string {
	if m.parent == nil {
		return segs
	}
	return m.parent.ParentSegs(append([]string{m.BaseName}, segs...))
}

func (m MemFSNode) Stat() (fs.FileInfo, error) {
	log.Printf("[memfs node] stat")
	return m, nil
}

func (m MemFSNode) Info() (fs.FileInfo, error) {
	log.Printf("[memfs node] info")
	return m, nil
}

func (m MemFSNode) Read(buf []byte) (int, error) {
	log.Printf("[memfs node] read")
	return m.data.Read(buf)
}

func (m MemFSNode) ReadDir(n int) ([]fs.DirEntry, error) {
	log.Printf("[memfs node] read dir (%d)", n)
	if m.isDir {
		entries := []fs.DirEntry{}
		for _, subdir := range m.Subdirs {
			entries = append(entries, subdir)
		}
		for _, fileNode := range m.FileNodes {
			entries = append(entries, fileNode)
		}
		if 0 <= n && n < len(entries) {
			return entries[:n], nil
		}
		return entries, nil
	}
	return nil, fs.ErrInvalid
}

func (m MemFSNode) Close() error {
	log.Printf("[memfs node] close")
	return nil
}

func (m MemFSNode) Name() string {
	log.Printf("[memfs node] name")
	return path.Join("memfs", m.fullName)
}

func (m MemFSNode) Size() int64 {
	log.Printf("[memfs node] size")
	return int64(m.data.Len())
}

func (m MemFSNode) Mode() fs.FileMode {
	log.Printf("[memfs node] mode")
	return fs.FileMode(0444)
}

func (m MemFSNode) Type() fs.FileMode {
	log.Printf("[memfs node] type")

	return fs.FileMode(0444)
}

func (m MemFSNode) ModTime() time.Time {
	log.Printf("[memfs node] mod time")

	return time.Now()
}

func (m MemFSNode) IsDir() bool {
	log.Printf("[memfs node] is dir")

	return m.isDir
}

func (m MemFSNode) Sys() interface{} {
	return nil
}
