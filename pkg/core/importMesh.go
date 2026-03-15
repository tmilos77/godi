package core

import (
	"fmt"
	"strings"
)

type ImportMesh struct {
	basePackage Package
	imports     map[string]struct {
		Package Package
		Alias   string
	}
}

func NewImportMesh(basePackage Package) *ImportMesh {
	return &ImportMesh{
		basePackage: basePackage,
		imports: make(map[string]struct {
			Package Package
			Alias   string
		}),
	}
}

func (im *ImportMesh) Add(pkg Package) {
	if _, ok := im.imports[pkg.PackagePath()]; ok {
		return
	}
	if pkg.PackagePath() == im.basePackage.PackagePath() || pkg.PackagePath() == "" {
		return
	}
	alias := fmt.Sprintf("i%d", len(im.imports)+1)
	im.imports[pkg.PackagePath()] = struct {
		Package Package
		Alias   string
	}{
		Package: pkg,
		Alias:   alias,
	}
}

func (im *ImportMesh) ImportLen() int {
	return len(im.imports)
}

func (im *ImportMesh) ReplaceAlias(tp Type) Type {
	alias, ok := im.imports[tp.Package().PackagePath()]
	if !ok {
		return tp.WithAlias("")
	}
	return tp.WithAlias(alias.Alias)
}

func (im *ImportMesh) ImportBlock() string {
	if len(im.imports) == 0 {
		return ""
	}
	sb := strings.Builder{}
	sb.WriteString("import (\n")
	for _, imp := range im.imports {
		sb.WriteString(fmt.Sprintf("\t%s \"%s\"\n", imp.Alias, imp.Package.PackagePath()))
	}
	sb.WriteString(")\n")
	return sb.String()
}

func (im *ImportMesh) XXX_PrefixType(tp Type) string {
	if tp.Package().PackagePath() == im.basePackage.PackagePath() || tp.Package().PackagePath() == "" {
		return tp.TypeName()
	}
	prefix, ok := im.imports[tp.Package().PackagePath()]
	if !ok {
		return fmt.Sprintf("not_imported_%s.%s", tp.Package().PackagePath(), tp.TypeName())
	}
	return fmt.Sprintf("%s.%s", prefix.Alias, tp.TypeName())
}
