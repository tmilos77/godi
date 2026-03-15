package marker

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tmilos/godi/pkg/core"
)

func argumentProcessor(defn *core.Definition, ann string) (bool, error) {
	myPrefix := "+godi:argument:"
	if !strings.HasPrefix(ann, myPrefix) {
		return false, nil
	}
	ann = ann[len(myPrefix):]
	parts := strings.SplitN(ann, ":", 2)
	if len(parts) != 2 {
		return true, fmt.Errorf("invalid argument annotation format, expected <index>,<value>")
	}
	index, err := strconv.Atoi(parts[0])
	if err != nil {
		return true, fmt.Errorf("invalid argument index %q, expected <index:int>,<value>: %w", parts[0], err)
	}
	if len(defn.Arguments) < index+1 {
		elementsToAdd := index + 1 - len(defn.Arguments)
		zeroedExtension := make([]any, elementsToAdd)
		defn.Arguments = append(defn.Arguments, zeroedExtension...)
	}

	var value any
	txtValue := parts[1]
	if strings.HasPrefix(txtValue, "\"") && strings.HasSuffix(txtValue, "\"") {
		value = strings.Trim(txtValue, "\"")
	} else if b, err := strconv.ParseBool(txtValue); err == nil {
		value = b
	} else if i, err := strconv.Atoi(txtValue); err == nil {
		value = i
	} else if f, err := strconv.ParseFloat(txtValue, 64); err == nil {
		value = f
	} else {
		value = core.Reference(txtValue)
	}

	defn.Arguments[index] = value
	return true, nil
}
