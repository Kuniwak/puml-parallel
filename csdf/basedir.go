package csdf

import (
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// BaseDirOf returns the directory the relative paths of REFER expressions are
// resolved against for a composition tree stored at treePath: the directory
// holding the tree. An empty treePath means the tree has no location of its own
// (it was read from standard input), whose base is the current directory.
func BaseDirOf(treePath string) string {
	if treePath == "" {
		return "."
	}
	return filepath.Dir(treePath)
}

// BaseDirOfTree returns the directory the relative paths of the !include
// lines of tree are resolved against, by BaseDirOf's rule: the directory of
// the file it was parsed from, the current directory when it has no path.
func BaseDirOfTree(tree *cst.SyntaxTree) string {
	return BaseDirOf(tree.Path)
}
