package astminify

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wundergraph/graphql-go-tools/v2/pkg/astnormalization"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/asttransform"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/internal/unsafeparser"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/internal/unsafeprinter"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/mondaytweaks"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/operationreport"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/testing/goldie"
)

func BenchmarkMinify(b *testing.B) {
	operation, err := os.ReadFile("operation1.graphql")
	assert.NoError(b, err)

	schema, err := os.ReadFile("simpleschema.graphql")
	assert.NoError(b, err)

	definition := unsafeparser.ParseGraphqlDocumentStringWithBaseSchema(string(schema))

	opts := MinifyOptions{
		SortAST: true,
	}

	buf := &bytes.Buffer{}
	m := NewMinifier()

	b.ReportAllocs()
	b.SetBytes(int64(len(operation)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		_, err = m.Minify(operation, &definition, opts, buf)
		if err != nil {
			b.Fatal(err)
		}
	}
}

type testCase struct {
	name          string
	operationFile string
	operationName string
	schemaFile    string
	sort          bool
}

func TestMinifier_Minify(t *testing.T) {
	testCases := []testCase{
		{
			name:          "operation1",
			operationFile: "operation1.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation2",
			operationFile: "operation2.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation3",
			operationFile: "operation3.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation4",
			operationFile: "operation4.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation5",
			operationFile: "operation5.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation6",
			operationFile: "operation6.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation7",
			operationFile: "operation7.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation8",
			operationFile: "operation8.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation9",
			operationFile: "operation9.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
		{
			name:          "operation10",
			operationFile: "operation10.graphql",
			operationName: "MyQuery",
			schemaFile:    "simpleschema.graphql",
			sort:          true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			operation, err := os.ReadFile(tc.operationFile)
			assert.NoError(t, err)

			schema, err := os.ReadFile(tc.schemaFile)
			assert.NoError(t, err)

			m := NewMinifier()
			assert.NoError(t, err)
			opts := MinifyOptions{
				Pretty:  true,
				SortAST: tc.sort,
			}
			definition := unsafeparser.ParseGraphqlDocumentStringWithBaseSchema(string(schema))
			buf := &bytes.Buffer{}
			_, err = m.Minify(operation, &definition, opts, buf)
			assert.NoError(t, err)
			minified := buf.String()

			assert.NoError(t, err)

			out := unsafeparser.ParseGraphqlDocumentString(minified)
			outPrint := unsafeprinter.Print(&out)

			def := unsafeparser.ParseGraphqlDocumentString(string(schema))
			err = asttransform.MergeDefinitionWithBaseSchema(&def)
			assert.NoError(t, err)

			best := unsafeparser.ParseGraphqlDocumentString(outPrint)
			normalizer := astnormalization.NewWithOpts(
				astnormalization.WithExtractVariables(),
				astnormalization.WithInlineFragmentSpreads(),
				astnormalization.WithRemoveFragmentDefinitions(),
				astnormalization.WithRemoveNotMatchingOperationDefinitions(),
				astnormalization.WithRemoveUnusedVariables(),
			)
			rep := &operationreport.Report{}
			normalizer.NormalizeNamedOperation(&best, &def, []byte(tc.operationName), rep)
			if rep.HasErrors() {
				t.Fatal(rep.Error())
			}
			bestNormalized := unsafeprinter.PrettyPrint(&best)

			orig := unsafeparser.ParseGraphqlDocumentString(string(operation))
			normalizer.NormalizeNamedOperation(&orig, &def, []byte(tc.operationName), rep)
			if rep.HasErrors() {
				t.Fatal(rep.Error())
			}
			origNormalized := unsafeprinter.PrettyPrint(&orig)

			if !tc.sort {
				assert.Equal(t, origNormalized, bestNormalized)
			}
			goldie.Assert(t, fmt.Sprintf("%s.min.graphql", tc.name), []byte(minified))
			goldie.Assert(t, fmt.Sprintf("%s.min.normalized.graphql", tc.name), []byte(bestNormalized))
			goldie.Assert(t, fmt.Sprintf("%s.normalized.graphql", tc.name), []byte(origNormalized))
			fmt.Printf("originalSize: %d, minifiedSize: %d, compression: %f\n", len(operation), len(minified), float64(len(minified))/float64(len(operation)))
		})
	}
}

func TestMinifier_PreserveMutationRootOrder(t *testing.T) {
	schema := `
		type Query { item(id: ID!): Item }
		type Mutation {
			create_item(item_name: String!): Item!
			archive_item(item_id: ID!): Item!
		}
		type Item { id: ID! url: String! }
	`
	definition := unsafeparser.ParseGraphqlDocumentStringWithBaseSchema(schema)

	setFlag := func(t *testing.T, value bool) {
		t.Helper()
		previous := mondaytweaks.PreserveMutationRootOrderInMinify.Load()
		mondaytweaks.PreserveMutationRootOrderInMinify.Store(value)
		t.Cleanup(func() {
			mondaytweaks.PreserveMutationRootOrderInMinify.Store(previous)
		})
	}

	minify := func(t *testing.T, operation string) string {
		t.Helper()
		buf := &bytes.Buffer{}
		madeReplacements, err := NewMinifier().Minify([]byte(operation), &definition, MinifyOptions{SortAST: true}, buf)
		require.NoError(t, err)
		require.True(t, madeReplacements, "minifier must extract a fragment for this test to be meaningful")
		return buf.String()
	}

	aliases := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("m%d", i)
		}
		return out
	}

	sortedAliases := func(n int) []string {
		out := aliases(n)
		slices.Sort(out)
		return out
	}

	aliasedOperation := func(operationType, field, argument string, n int) string {
		fields := make([]string, n)
		for i := range fields {
			fields[i] = fmt.Sprintf(`m%d: %s(%s: "%d") { id url }`, i, field, argument, i)
		}
		return fmt.Sprintf("%s { %s }", operationType, strings.Join(fields, " "))
	}

	// assertOrder checks that each alias appears in out, as "<alias>: ", in the given order.
	assertOrder := func(t *testing.T, out string, order []string) {
		t.Helper()
		last := -1
		for _, alias := range order {
			idx := strings.Index(out, alias+": ")
			require.NotEqual(t, -1, idx, "alias %s not found in %s", alias, out)
			require.Greater(t, idx, last, "alias %s out of order in %s", alias, out)
			last = idx
		}
	}

	mutation := aliasedOperation("mutation", "create_item", "item_name", 11)

	t.Run("aliases m0..m10", func(t *testing.T) {
		setFlag(t, true)
		out := minify(t, mutation)
		assertOrder(t, out, aliases(11))
		assert.Regexp(t, `fragment \w+ on Item \{id url\}`, out)
	})

	t.Run("nested selection sets still sort", func(t *testing.T) {
		setFlag(t, true)
		// Child selections are written as { url id }; only the mutation root keeps its order.
		out := minify(t, strings.ReplaceAll(mutation, "{ id url }", "{ url id }"))
		assertOrder(t, out, aliases(11))
		assert.Regexp(t, `fragment \w+ on Item \{id url\}`, out)
	})

	t.Run("mixed fields", func(t *testing.T) {
		setFlag(t, true)
		out := minify(t, `mutation { b: create_item(item_name: "b") { id url } a: archive_item(item_id: "1") { id url } c: create_item(item_name: "c") { id url } }`)
		assertOrder(t, out, []string{"b", "a", "c"})
	})

	t.Run("query root still sorts", func(t *testing.T) {
		setFlag(t, true)
		out := minify(t, aliasedOperation("query", "item", "id", 11))
		assertOrder(t, out, sortedAliases(11))
	})

	t.Run("flag off", func(t *testing.T) {
		setFlag(t, false)
		out := minify(t, mutation)
		assertOrder(t, out, sortedAliases(11))
	})
}
