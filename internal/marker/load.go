package marker

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/packages"
)

func LoadPackageAnnotations(pkg *packages.Package, prefix string) map[string][]string {
	annotations := make(map[string][]string)
	for _, file := range pkg.Syntax {
		inspectFile(pkg, file, prefix, annotations)
	}
	return annotations
}

func inspectFile(pkg *packages.Package, file *ast.File, prefix string, result map[string][]string) {
	previousEnd := token.NoPos
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok {
			var annotations []string
			if fn.Doc != nil {
				annotations = extractAnnotations(prefix, fn.Doc)
			}
			if len(annotations) > 0 {
				result[fn.Name.Name] = append(result[fn.Name.Name], annotations...)
				//fmt.Printf(
				//	"Func %s\nAnnotations:\n%s\n\n",
				//	fn.Name.Name,
				//	strings.Join(annotations, "\n"),
				//)
			}
			previousEnd = fn.End()
			continue
		}
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}

		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			if ts.Name.Name == "App" {
				fmt.Print("")
			}

			comments := collectLeadingComments(file, gen, previousEnd)

			previousEnd = ts.End()

			annotations := extractAnnotations(prefix, comments...)

			if len(annotations) > 0 {
				tp := pkg.Types.Scope().Lookup(ts.Name.Name).Type()
				result[tp.String()] = append(result[tp.String()], annotations...)
			}
		}
	}

}

func collectLeadingComments(
	file *ast.File,
	gen *ast.GenDecl,
	previousEnd token.Pos,
) []*ast.CommentGroup {

	var groups []*ast.CommentGroup

	if gen.Doc != nil {
		groups = append(groups, gen.Doc)
	}

	declPos := gen.Pos()

	for i := len(file.Comments) - 1; i >= 0; i-- {
		cg := file.Comments[i]

		if cg.End() < declPos {

			if cg.End() < previousEnd {
				break
			}

			// Avoid duplicating Doc
			if gen.Doc != nil && cg == gen.Doc {
				continue
			}

			groups = append([]*ast.CommentGroup{cg}, groups...)
		}
	}

	return groups
}

func extractAnnotations(prefix string, comments ...*ast.CommentGroup) []string {
	var result []string
	for _, cg := range comments {
		for _, c := range cg.List {
			txt := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))

			if strings.HasPrefix(txt, prefix) {
				result = append(result, txt)
			}
		}
	}
	return result
}
