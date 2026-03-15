package marker

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/tmilos/godi/pkg/core"
	"github.com/tmilos/godi/pkg/util"
)

func factoryProcessor(defn *core.Definition, ann string) (bool, error) {
	myPrefix := "+godi:factory:"
	if !strings.HasPrefix(ann, myPrefix) {
		return false, nil
	}
	ann = ann[len(myPrefix):]
	parts := strings.SplitN(ann, ",", 2)
	if len(parts) != 2 {
		return true, fmt.Errorf("invalid factory annotation format, expected <type>,<method>")
	}

	tp := core.ParseTypeWrapped(parts[0])
	if tp == nil {
		return true, fmt.Errorf("invalid factory %q", parts[0])
	}

	method := parts[1]
	if !util.IsValidGoVariableName(method) {
		return true, fmt.Errorf("invalid factory method name %q", method)
	}
	runeSlice := []rune(method)
	if !unicode.IsUpper(runeSlice[0]) {
		return true, fmt.Errorf("factory method name %q must start with an uppercase letter", method)
	}
	
	defn.FactoryType = tp
	defn.FactoryMethod = method

	return true, nil
}
