package core

import (
	"fmt"

	"github.com/tmilos/godi/pkg/util"
)

var _ fmt.Stringer = (*Constructor)(nil)

type Constructor struct {
	Type
	forType  Type
	hasError bool
	params   []any
}

func NewConstructor(constructorFunc Type, forType Type, hasError bool, params []any) Constructor {
	return Constructor{
		Type:     constructorFunc,
		forType:  forType,
		hasError: hasError,
		params:   params,
	}
}

func (c Constructor) ForType() Type {
	return c.forType
}

func (c Constructor) Params() []any {
	return c.params
}

func (c Constructor) HasError() bool {
	return c.hasError
}

func (c Constructor) String() string {
	e := ""
	if c.HasError() {
		e = ", error"
	}
	return fmt.Sprintf("%s : %s%s %v", c.Type.String(), c.forType.String(), e, util.Map(c.params, func(t any) string {
		return fmt.Sprintf("%v", t)
	}))
}

func (c Constructor) varName(i int) string {
	a := byte(97)
	return fmt.Sprintf("%c", a+byte(i))
}

//func (c Constructor) MakeFile(basePackage Package) (string, string) {
//	importMesh := NewImportMesh(basePackage)
//
//	importMesh.Add(c.Package())
//	importMesh.Add(c.ForType().Package())
//	for _, param := range c.Params() {
//		if tp, ok := param.(Type); ok {
//			importMesh.Add(tp.Package())
//		}
//	}
//
//	sb := strings.Builder{}
//	sb.WriteString("package di\n")
//	sb.WriteString("\n")
//	if importMesh.ImportLen() > 0 {
//		sb.WriteString(importMesh.ImportBlock())
//		sb.WriteString("\n")
//	}
//	functionName := fmt.Sprintf("Ctor_%s", c.VarName())
//	sb.WriteString(fmt.Sprintf("func %s(", functionName))
//	for i, param := range c.Params() {
//		var txt string
//		if tp, ok := param.(Type); ok {
//			txt = fmt.Sprintf("%s %s", c.varName(i), importMesh.ReplaceAlias(tp).String())
//		} else {
//			tp := reflect.TypeOf(param)
//			txt = fmt.Sprintf("%s %s", c.varName(i), tp.Name())
//		}
//		if i > 0 {
//			sb.WriteString(", ")
//		}
//		sb.WriteString(txt)
//	}
//	sb.WriteString(") ")
//	if c.HasError() {
//		sb.WriteString("(")
//		sb.WriteString(importMesh.ReplaceAlias(c.ForType()).String())
//		sb.WriteString(", error)")
//	} else {
//		sb.WriteString(importMesh.ReplaceAlias(c.ForType()).String())
//	}
//	sb.WriteString(" {\n")
//	sb.WriteString("\treturn ")
//	sb.WriteString(importMesh.ReplaceAlias(c.Type).String())
//	sb.WriteString("(")
//	for i := range c.Params() {
//		if i > 0 {
//			sb.WriteString(", ")
//		}
//		sb.WriteString(c.varName(i))
//	}
//	sb.WriteString(")\n")
//	sb.WriteString("}\n")
//	return sb.String(), functionName
//}
