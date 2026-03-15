package internal

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
)

type ModuleInfo interface {
	Dump()

	Dir() string
	ModulePath() string
	Requirements() map[string]Requirement

	DirToPackage(dir string) (string, bool)
	PackageToDir(packagePath string) (string, bool)
	ContainsPackage(packagePath string) bool

	FullPackageToRelative(packagePath string) (string, bool)
	RelativeToFullPackage(relPath string) string
}

func NewModuleInfo(dir, modulePath string, requirements ...Requirement) ModuleInfo {
	reqMap := make(map[string]Requirement)
	for _, r := range requirements {
		reqMap[r.Path] = r
	}
	return &moduleInfo{
		dir:          dir,
		modulePath:   modulePath,
		requirements: reqMap,
	}
}

func ParseModule(dir string) (ModuleInfo, error) {
	dd, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	dir = filepath.Clean(dd)
	fi, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("not a directory %s", dir)
	}
	b, err := os.ReadFile(path.Join(dir, "go.mod"))
	if err != nil {
		return nil, err
	}

	f, err := modfile.Parse("go.mod", b, nil)
	if err != nil {
		return nil, fmt.Errorf("error parsing go.mod: %w", err)
	}

	fmt.Printf("Parsing module in dir %s\n", dir)

	m := &moduleInfo{
		dir:          dir,
		modulePath:   f.Module.Mod.Path,
		requirements: make(map[string]Requirement),
		packageNames: make(map[string]string),
	}
	for _, r := range f.Require {
		if r.Indirect {
			continue
		}
		m.requirements[r.Mod.Path] = Requirement{
			Path:     r.Mod.Path,
			Version:  r.Mod.Version,
			Indirect: r.Indirect,
		}
	}

	if err := m.loadModulePackageMap("./..."); err != nil {
		return nil, err
	}
	for _, req := range m.requirements {
		if err := m.loadModulePackageMap(req.Path + "/..."); err != nil {
			return nil, err
		}
	}

	return m, nil
}

type moduleInfo struct {
	dir          string
	modulePath   string
	requirements map[string]Requirement

	packageNames map[string]string
}

func (m *moduleInfo) Dump() {
	fmt.Println("")
	fmt.Println("Module Dump START ==============================")
	fmt.Printf("module dump %s\n", m.modulePath)
	fmt.Printf("dir: %s\n", m.dir)
	fmt.Printf("requirements:\n")
	for _, r := range m.requirements {
		indirectStr := ""
		if r.Indirect {
			indirectStr = " // indirect"
		}
		fmt.Printf("  - %s %s%s\n", r.Path, r.Version, indirectStr)
	}
	fmt.Printf("package names:\n")
	for pkg, name := range m.packageNames {
		fmt.Printf("  - %s (%s)\n", pkg, name)
	}
	fmt.Println("Module Dump END ===============================")
	fmt.Println("")
}

func (m *moduleInfo) PackageName(packagePath string) string {
	return m.packageNames[packagePath]
}

func (m *moduleInfo) ContainsPackage(packagePath string) bool {
	_, ok := m.PackageToDir(packagePath)
	return ok
}

func (m *moduleInfo) FullPackageToRelative(packagePath string) (string, bool) {
	if !strings.HasPrefix(packagePath, m.modulePath) {
		return "", false
	}
	relPath := strings.TrimPrefix(packagePath, m.modulePath)
	if strings.HasPrefix(relPath, "/") {
		relPath = strings.TrimPrefix(relPath, "/")
	}
	return relPath, true
}

func (m *moduleInfo) RelativeToFullPackage(relPath string) string {
	packagePath := path.Join(m.modulePath, relPath)
	return packagePath
}

func (m *moduleInfo) PackageToDir(packagePath string) (string, bool) {
	if !strings.HasPrefix(packagePath, m.modulePath) {
		return "", false
	}
	relPath := strings.TrimPrefix(packagePath, m.modulePath)
	if strings.HasPrefix(relPath, "/") {
		relPath = strings.TrimPrefix(relPath, "/")
	}
	dir := path.Join(m.dir, relPath)
	return dir, true
}

func (m *moduleInfo) DirToPackage(dir string) (string, bool) {
	if !strings.HasPrefix(dir, m.dir) {
		return "", false
	}
	relPath := strings.TrimPrefix(dir, m.dir)
	if strings.HasPrefix(relPath, string(os.PathSeparator)) {
		relPath = strings.TrimPrefix(relPath, string(os.PathSeparator))
	}
	packagePath := path.Join(m.modulePath, relPath)
	return packagePath, true
}

func (m *moduleInfo) Dir() string {
	return m.dir
}

func (m *moduleInfo) ModulePath() string {
	return m.modulePath
}

func (m *moduleInfo) Requirements() map[string]Requirement {
	return m.requirements
}

func (m *moduleInfo) loadModulePackageMap(modulePath string) error {
	fmt.Printf("\ngo list %s\n", modulePath)
	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}} {{.Name}}", modulePath)
	cmd.Dir = m.dir
	out, err := cmd.CombinedOutput()
	fmt.Println(string(out))
	if err != nil {
		return fmt.Errorf("failed to list module packages: %w: %s", err, string(out))
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, " ")
		if len(parts) != 2 {
			return fmt.Errorf("failed to parse module %s packages: %s", modulePath, line)
		}
		m.packageNames[parts[0]] = parts[1]
	}
	return nil
}

type Requirement struct {
	Path     string
	Version  string
	Indirect bool
}
