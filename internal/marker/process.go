package marker

import (
	"fmt"

	"github.com/tmilos/godi/pkg/core"
)

func ProcessAnnotations(cb core.ContainerBuilder, annotations map[string][]string) error {
	for id, anns := range annotations {
		defn := cb.Get(id)
		if defn == nil {
			defn = &core.Definition{
				ForType: core.ParseTypeWrapped(id),
			}
			cb.Set(id, defn)
		}
		for _, ann := range anns {
			for _, processor := range annotationProcessors {
				handled, err := processor(defn, ann)
				if err != nil {
					return fmt.Errorf("error processing annotation %q for %s: %w", ann, id, err)
				}
				if handled {
					break
				}
			}
		}
	}
	return nil
}

type annotationProcessor func(defn *core.Definition, ann string) (bool, error)

var annotationProcessors = []annotationProcessor{
	factoryProcessor,
	argumentProcessor,
}
