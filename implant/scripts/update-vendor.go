package main

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)


var srcDirs = []string{
	"../phantom",
	"../../protobuf/commonpb",
	"../../protobuf/dnspb",
	"../../protobuf/phantompb",
}

func fatalf(format string, a ...interface{}) {
	panic(fmt.Sprintf(format, a...))
}

func getImports(imports map[string]struct{}, dir string) error {
	fset := token.NewFileSet()
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}

		for _, imp := range file.Imports {
			impPath := strings.ToLower(imp.Path.Value)

			if strings.HasPrefix(impPath, `"github.com/cryptdefender3232/phantom`) {
				continue
			}

			imports[imp.Path.Value] = struct{}{}
		}

		return nil
	})
}

func main() {
	if len(os.Args) < 2 {
		fatalf("expected temporary directory argument")
	}

	dir := os.Args[1]
	imports := make(map[string]struct{})

	for _, srcDir := range srcDirs {
		err := getImports(imports, srcDir)
		if err != nil {
			fatalf("error walking directory: %v", err)
		}
	}

	var buf bytes.Buffer
	buf.WriteString("package phantom\n\nimport (\n")
	for imp := range imports {
		buf.WriteString("\t _ ")
		buf.WriteString(imp)
		buf.WriteByte('\n')
	}
	buf.WriteString(")\n")

	err := os.WriteFile(filepath.Join(dir, "imports.go"), buf.Bytes(), 0660)
	if err != nil {
		fatalf("error creating file: %v", err)
	}
}
