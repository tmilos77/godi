package compiler

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmilos/godi/internal/builder"
	"github.com/tmilos/godi/pkg/core"
)

type compilerPackagesStdTestCase struct {
	path                string
	expectedDefinitions map[string]*core.Definition
}

func newCompilerPackagesStdTestSuite(testCases []compilerPackagesStdTestCase) *compilerPackagesStdTestSuite {
	return &compilerPackagesStdTestSuite{
		testCases: testCases,
		c:         NewCompiler(),
	}
}

type compilerPackagesStdTestSuite struct {
	testCases []compilerPackagesStdTestCase
	c         core.Compiler
	cb        core.ContainerBuilder
}

func (s *compilerPackagesStdTestSuite) AddPass(cp core.CompilerPass, priority int) {
	s.c.AddPass(cp, priority)
}

func (s *compilerPackagesStdTestSuite) CB() core.ContainerBuilder {
	return s.cb
}

func (s *compilerPackagesStdTestSuite) Test(t *testing.T) {
	for _, data := range s.testCases {
		title := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(data.path, "../"), "../"), "../")
		t.Run(title, func(t *testing.T) {
			s.cb = builder.NewContainerBuilder(data.path)
			require.NoError(t, s.c.Compile(s.cb))

			for id, expectedDefn := range data.expectedDefinitions {
				t.Run(id, func(t *testing.T) {
					require.True(t, s.cb.Has(id), "expected definition %s to be present", id)
					defn := s.cb.Get(id)
					require.NotNil(t, defn, "definition %s should not be nil", id)
					expectedForTypeStr := id
					if expectedDefn.ForType != nil {
						expectedForTypeStr = expectedDefn.ForType.String()
					}
					assert.Equal(t, expectedForTypeStr, defn.ForType.String(), "ForType mismatch for %s", id)
					if expectedDefn.Constructor != nil {
						require.NotNil(t, defn.Constructor, "Constructor should not be nil for %s", id)
						assert.Equal(t, expectedDefn.Constructor.String(), defn.Constructor.String(), "Constructor mismatch for %s", id)
					} else {
						assert.Nil(t, defn.Constructor, "Constructor should be nil for %s", id)
					}
				})
			}
		})
	}
}
