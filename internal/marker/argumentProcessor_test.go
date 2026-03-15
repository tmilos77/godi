package marker

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tmilos/godi/pkg/core"
)

func TestArgumentProcessor(t *testing.T) {
	tests := []struct {
		annotation        string
		expectedError     string
		expectedHandled   bool
		expectedArguments core.DefinitionArguments
	}{
		{
			"+godi:argument:0:\"hello\"",
			"",
			true,
			core.DefinitionArguments{"hello"},
		},
		{
			"+godi:argument:1:\"hello\"",
			"",
			true,
			core.DefinitionArguments{nil, "hello"},
		},
		{
			"+godi:argument:2:true",
			"",
			true,
			core.DefinitionArguments{nil, nil, true},
		},
		{
			"+godi:argument:2:33",
			"",
			true,
			core.DefinitionArguments{nil, nil, 33},
		},
		{
			"+godi:argument:2:1.23",
			"",
			true,
			core.DefinitionArguments{nil, nil, float64(1.23)},
		},
		{
			"+godi:argument:2:github.com/some/module.Type",
			"",
			true,
			core.DefinitionArguments{nil, nil, core.Reference("github.com/some/module.Type")},
		},
		// TODO: negative cases
	}
	for _, test := range tests {
		t.Run(test.annotation, func(t *testing.T) {
			defn := &core.Definition{
				ForType: core.ParseTypeWrapped("github.com/tmilos/godi/examples/basic.App"),
			}
			handled, err := argumentProcessor(defn, test.annotation)
			if test.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.expectedError)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, test.expectedHandled, handled)
			if test.expectedHandled {
				assert.Equal(t, test.expectedArguments, defn.Arguments)
			}
		})
	}
}
