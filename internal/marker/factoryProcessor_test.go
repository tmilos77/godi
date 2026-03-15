package marker

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tmilos/godi/pkg/core"
)

func TestFactoryProcessor(t *testing.T) {
	tests := []struct {
		annotation      string
		expectedError   string
		expectedHandled bool
		expectedFactory string
		expectedMethod  string
	}{
		{
			"+godi:something:else",
			"",
			false,
			"",
			"",
		},
		{
			"+godi:factory:github.com/tmilos/godi/examples/basic.AppFactory,CreateApp",
			"",
			true,
			"github.com/tmilos/godi/examples/basic.AppFactory",
			"CreateApp",
		},
		{
			"+godi:factory:github.com/tmilos/godi/examples/basic.AppFactory",
			"invalid factory annotation format, expected <type>,<method>",
			false,
			"",
			"",
		},
		{
			"+godi:factory:github.com/tmilos/godi/examples/invalid/type,CreateApp",
			"invalid factory \"github.com/tmilos/godi/examples/invalid/type\"",
			false,
			"",
			"",
		},
		{
			"+godi:factory:github.com/tmilos/godi/examples/basic.AppFactory,1Cr eateApp",
			"invalid factory method name \"1Cr eateApp\"",
			false,
			"",
			"",
		},
		{
			"+godi:factory:github.com/tmilos/godi/examples/basic.AppFactory,createApp",
			"factory method name \"createApp\" must start with an uppercase letter",
			false,
			"",
			"",
		},
	}

	for _, test := range tests {
		t.Run(test.annotation, func(t *testing.T) {
			defn := &core.Definition{
				ForType: core.ParseTypeWrapped("github.com/tmilos/godi/examples/basic.App"),
			}
			handled, err := factoryProcessor(defn, test.annotation)
			if test.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.expectedError)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, test.expectedHandled, handled)
			if test.expectedHandled {
				assert.Equal(t, test.expectedFactory, defn.FactoryType.String())
				assert.Equal(t, test.expectedMethod, defn.FactoryMethod)
			}
		})
	}
}
