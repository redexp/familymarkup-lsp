package state

import (
	"path/filepath"
	s "strings"

	. "github.com/redexp/familymarkup-lsp/v2/types"
	. "github.com/redexp/familymarkup-lsp/v2/utils"
)

type File struct {
	Uri  Uri
	Path []string
}

type Files map[Uri]*File

func (files Files) Add(uri Uri, folder Uri) {
	files[uri] = CreateFile(uri, folder)
}

func (files Files) Find(surname string, name string) (list []Uri) {
	for uri, file := range files {
		fi := -1

		for i, dir := range file.Path {
			if dir == surname {
				fi = i
				break
			}
		}

		if fi == -1 {
			continue
		}

		for i := fi + 1; i < len(file.Path); i++ {
			dir := file.Path[i]

			if dir == name {
				list = append(list, uri)
				break
			}
		}
	}

	return
}

type FilesTree map[string]*FileTree

type FileTree struct {
	Name     string
	File     *File
	Family   *Family
	Member   *Member
	Children FilesTree
}

func CreateFile(uri Uri, folder Uri) (file *File) {
	path, _ := UriToPath(uri)

	file = &File{
		Uri: uri,
	}

	path = s.TrimPrefix(path, folder)
	path = s.TrimLeft(path, "/")

	file.Path = s.Split(path, "/")

	count := len(file.Path)

	if count > 0 {
		last := file.Path[count-1]
		file.Path[count-1] = s.TrimSuffix(last, filepath.Ext(last))
	}

	return
}
