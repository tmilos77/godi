package core

import (
	"path"
	"path/filepath"
)

type Package string

func NewPackage(path string) Package {
	return Package(path)
}

func (p Package) PackagePath() string {
	return string(p)
}

func (p Package) PackageName() string {
	return filepath.Base(string(p))
}

func (p Package) SubPackage(name string) Package {
	return NewPackage(path.Join(string(p), name))
}
