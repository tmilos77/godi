package core

import (
	"fmt"
	"go/types"
	"strings"

	"gopkg.in/yaml.v3"
)

type Type interface {
	fmt.Stringer
	yaml.Unmarshaler

	Package() Package
	TypeName() string
	IsPointer() bool
	PointerTo() Type
	WithAlias(alias string) Type
	VarName() string
}

type TypeWithGoType interface {
	Type
	GoType() types.Type
	SetGoType(goType types.Type)
}

type TypeWrapper struct {
	Type
}

func WrapType(tp Type) *TypeWrapper {
	if tw, ok := tp.(*TypeWrapper); ok {
		return tw
	}
	return &TypeWrapper{
		Type: tp,
	}
}

func (w *TypeWrapper) UnmarshalYAML(node *yaml.Node) error {
	x := &typeImpl{}
	if err := node.Decode(x); err != nil {
		return err
	}
	w.Type = x
	return nil
}

func (w *TypeWrapper) MarshalYAML() (interface{}, error) {
	if w == nil || w.Type == nil {
		return nil, nil
	}
	return w.Type, nil
}

var _ Type = (*TypeWrapper)(nil)

var _ Type = (*typeImpl)(nil)
var _ TypeWithGoType = (*typeImpl)(nil)

type typeImpl struct {
	pkg       Package
	name      string
	pointerTo Type
	goType    types.Type
}

func ParseTypeWrapped(txt string) *TypeWrapper {
	tp := ParseType(txt)
	if tp == nil {
		return nil
	}
	return WrapType(tp)
}

func ParseType(txt string) Type {
	if strings.HasPrefix(txt, "*********") {
		// prevent stackoverflow and such stuff, why would anyone do that?
		return nil
	}
	if strings.HasPrefix(txt, "*") {
		txt = txt[1:]
		tp := ParseType(txt)
		return &typeImpl{
			pointerTo: tp,
		}
	}
	var pkgPath string
	var typeName string
	lastInd := strings.LastIndex(txt, ".")
	if lastInd > -1 {
		pkgPath = txt[:lastInd]
		typeName = txt[lastInd+1:]
	} else {
		typeName = txt
	}
	if strings.Contains(typeName, "/") {
		return nil
	}
	return &typeImpl{
		pkg:  NewPackage(pkgPath),
		name: typeName,
	}
}

func NewType(pkg Package, name string) Type {
	return &TypeWrapper{
		Type: &typeImpl{
			pkg:  pkg,
			name: name,
		},
	}
}

func NewPointerToType(tp Type) Type {
	return &TypeWrapper{
		Type: &typeImpl{
			pointerTo: tp,
		},
	}
}

func (t typeImpl) Package() Package {
	if t.pointerTo != nil {
		return t.pointerTo.Package()
	}
	return t.pkg
}

func (t typeImpl) TypeName() string {
	if t.pointerTo != nil {
		return t.pointerTo.TypeName()
	}
	return t.name
}

func (t typeImpl) IsPointer() bool {
	return t.pointerTo != nil
}

func (t typeImpl) PointerTo() Type {
	return t.pointerTo
}

func (t typeImpl) WithAlias(alias string) Type {
	if t.pointerTo != nil {
		tp := t.pointerTo.WithAlias(alias)
		return &typeImpl{
			pointerTo: tp,
		}
	}
	return &typeImpl{
		pkg:  NewPackage(alias),
		name: t.name,
	}
}

func (t typeImpl) String() string {
	if t.pointerTo != nil {
		result := t.pointerTo.String()
		return "*" + result
	}
	if t.pkg.PackagePath() == "" {
		return t.name
	}
	return fmt.Sprintf("%s.%s", t.pkg.PackagePath(), t.name)
}

func (t typeImpl) VarName() string {
	tn := strings.TrimPrefix(t.String(), "*")
	tn = strings.ReplaceAll(tn, "/", "_")
	tn = strings.ReplaceAll(tn, ".", "_")
	return tn
}

func (t *typeImpl) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		tp := ParseType(value.Value)
		if tp == nil {
			return fmt.Errorf("too many pointers")
		}
		t.pkg = tp.Package()
		t.name = tp.TypeName()
		t.pointerTo = tp.PointerTo()
		return nil
	}
	return fmt.Errorf("expected a scalar node, found %d", value.Kind)
}

func (t *typeImpl) MarshalYAML() (interface{}, error) {
	return t.String(), nil
}

func (t *typeImpl) GoType() types.Type {
	return t.goType
}

func (t *typeImpl) SetGoType(goType types.Type) {
	t.goType = goType
}
