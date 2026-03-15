package builder

import (
	"github.com/tmilos/godi/pkg/core"
	"golang.org/x/tools/go/packages"
)

var _ core.ContainerBuilder = (*containerBuilder)(nil)

type containerBuilder struct {
	moduleDir  string                    `yaml:"-"`
	extensions map[string]core.Extension `yaml:"-"`

	Parameters map[string]any                `yaml:"parameters,omitempty" json:"parameters,omitempty"`
	Services   core.ContainerBuilderServices `yaml:"services,omitempty" json:"services,omitempty"`

	// old ===========================

	//Module       core.DirableModule
	//types        map[string]core.TypeDeclaration
	//constructors map[string]core.Constructor
}

func (cb *containerBuilder) ModuleDir() string {
	return cb.moduleDir
}

func (cb *containerBuilder) SetModuleDir(dir string) {
	cb.moduleDir = dir
}

func (cb *containerBuilder) GetParameters() map[string]any {
	return cb.Parameters
}

func (cb *containerBuilder) GetParameter(name string) any {
	return cb.Parameters[name]
}

func (cb *containerBuilder) GetServices() core.ContainerBuilderServices {
	return cb.Services
}

func (cb *containerBuilder) Has(name string) bool {
	_, ok := cb.Services[name]
	return ok
}

func (cb *containerBuilder) Get(name string) *core.Definition {
	return cb.Services[name]
}

func (cb *containerBuilder) Set(name string, defn *core.Definition) {
	cb.Services[name] = defn
}

func NewContainerBuilder(moduleDir string) core.ContainerBuilder {
	return &containerBuilder{
		moduleDir: moduleDir,
		Services:  core.ContainerBuilderServices{},
		//Module: mod,
		//
		//types:        make(map[string]core.TypeDeclaration),
		//constructors: make(map[string]core.Constructor),
	}
}

// ContainerBuilderWithPackages ==========================

var _ core.ContainerBuilderWithPackages = (*containerBuilderWithPackages)(nil)

func NewContainerBuilderWithPackages(cb core.ContainerBuilder) core.ContainerBuilderWithPackages {
	if cbp, ok := cb.(core.ContainerBuilderWithPackages); ok {
		return cbp
	}
	return &containerBuilderWithPackages{
		ContainerBuilder: cb,
	}
}

type containerBuilderWithPackages struct {
	core.ContainerBuilder
	packages []*packages.Package
	module   core.Module
}

func (c *containerBuilderWithPackages) Packages() []*packages.Package {
	return c.packages
}

func (c *containerBuilderWithPackages) SetPackages(packages []*packages.Package) {
	c.packages = packages
}

func (c *containerBuilderWithPackages) Module() core.Module {
	return c.module
}

func (c *containerBuilderWithPackages) SetModule(m core.Module) {
	c.module = m
}

// OLD ===========================

//func (cb *containerBuilder) Dump() {
//	fmt.Println("")
//	fmt.Println("Container Builder Dump START ===============================")
//	//fmt.Println("Types:")
//	//for _, t := range cb.types {
//	//	fmt.Printf("  %s\n", t.String())
//	//}
//	fmt.Println("Constructors:")
//	for _, c := range cb.constructors {
//		fmt.Printf("  %s\n", c.String())
//	}
//	fmt.Println("Container Builder Dump END ===============================")
//	fmt.Println("")
//}
//
//func (cb *containerBuilder) AddType(td core.TypeDeclaration) {
//	key := td.String()
//	_, ok := cb.types[key]
//	if ok {
//		panic(fmt.Errorf("duplicate type: %s", key))
//	}
//	cb.types[key] = td
//}
//
//func (cb *containerBuilder) AddConstructor(c core.Constructor) {
//	key := c.String()
//	_, ok := cb.constructors[key]
//	if ok {
//		panic(fmt.Errorf("duplicate constructor: %s", key))
//	}
//	cb.constructors[key] = c
//}
//
//func (cb *containerBuilder) Build() error {
//	dir := filepath.Join(cb.Module.Dir(), "internal", "di")
//	if err := os.MkdirAll(dir, 0755); err != nil {
//		return fmt.Errorf("error creating directory %s: %w", dir, err)
//	}
//	diPackage := cb.Module.SubPackage("internal").SubPackage("di")
//
//	entries, err := os.ReadDir(dir)
//	if err != nil {
//		return fmt.Errorf("error reading directory %s: %w", dir, err)
//	}
//	for _, e := range entries {
//		if e.IsDir() {
//			continue
//		}
//		if e.Name() == "a_di_container.go" {
//			continue
//		}
//		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
//			return fmt.Errorf("error removing file %s: %w", filepath.Join(dir, e.Name()), err)
//		}
//	}
//
//	methodMap := map[string]string{}
//
//	for _, c := range cb.constructors {
//		txt, functionName := c.MakeFile(diPackage)
//
//		methodMap[c.ForType().String()] = functionName
//		filename := fmt.Sprintf("%s.go", strings.ToLower(functionName))
//		err := os.WriteFile(filepath.Join(dir, filename), []byte(txt), 0644)
//		if err != nil {
//			return fmt.Errorf("error creating file %s: %w", filepath.Join(dir, filename), err)
//		}
//	}
//
//	sb := strings.Builder{}
//	sb.WriteString("package di\n\n")
//	sb.WriteString("var MethodMap = map[string]interface{}{\n")
//	for typeName, functionName := range methodMap {
//		sb.WriteString(fmt.Sprintf("\t\"%s\": %s,\n", typeName, functionName))
//	}
//	sb.WriteString("}\n")
//
//	err = os.WriteFile(filepath.Join(dir, "a_di_methodmap.go"), []byte(sb.String()), 0644)
//	if err != nil {
//		return fmt.Errorf("error creating file %s: %w", filepath.Join(dir, "a_di_methodmap.go"), err)
//	}
//
//	return nil
//}
