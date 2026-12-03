package graphql_datasource

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wundergraph/graphql-go-tools/v2/pkg/engine/plan"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/engine/resolve"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/mondaytweaks"
)

// TestGraphQLDataSource_MergedMutationKeepsRootOrder plans an 11-alias mutation that is
// merged into one upstream fetch (MergeContiguousMutationRootFields) and minified, and
// checks that the upstream query keeps the aliases in document order only when
// PreserveMutationRootOrderInMinify is on. The child selection has three fields so the
// minified body (with a fragment) is shorter than the printed one and the planner uses it.
func TestGraphQLDataSource_MergedMutationKeepsRootOrder(t *testing.T) {
	const fieldCount = 11

	schema := `
		type Query {
			item(id: ID!): Item
		}
		type Mutation {
			create_item(item_name: String!): Item!
		}
		type Item {
			id: ID!
			name: String!
			url: String!
		}
	`

	fields := make([]string, fieldCount)
	documentOrder := make([]string, fieldCount)
	for i := range fieldCount {
		documentOrder[i] = fmt.Sprintf("m%d", i)
		fields[i] = fmt.Sprintf(`m%d: create_item(item_name: "%d") { id name url }`, i, i)
	}
	sortedOrder := slices.Clone(documentOrder)
	slices.Sort(sortedOrder)

	operation := fmt.Sprintf("mutation CreateItems { %s }", strings.Join(fields, " "))

	setFlag := func(t *testing.T, flag interface {
		Load() bool
		Store(bool)
	}, value bool) {
		t.Helper()
		previous := flag.Load()
		flag.Store(value)
		t.Cleanup(func() {
			flag.Store(previous)
		})
	}

	upstreamQuery := func(t *testing.T) string {
		t.Helper()

		config := plan.Configuration{
			DataSources: []plan.DataSource{
				mustDataSourceConfiguration(t, "items",
					&plan.DataSourceMetadata{
						RootNodes: []plan.TypeField{
							{TypeName: "Query", FieldNames: []string{"item"}},
							{TypeName: "Mutation", FieldNames: []string{"create_item"}},
						},
						ChildNodes: []plan.TypeField{
							{TypeName: "Item", FieldNames: []string{"id", "name", "url"}},
						},
					},
					mustCustomConfiguration(t, ConfigurationInput{
						Fetch:               &FetchConfiguration{URL: "https://items.service"},
						SchemaConfiguration: mustSchema(t, nil, schema),
					}),
				),
			},
			Fields: plan.FieldConfigurations{
				{
					TypeName:  "Mutation",
					FieldName: "create_item",
					Arguments: []plan.ArgumentConfiguration{
						{Name: "item_name", SourceType: plan.FieldArgumentSource},
					},
				},
			},
			MinifySubgraphOperations:     true,
			DisableResolveFieldPositions: true,
		}

		syncPlan := planSubgraphOperationTest(t, schema, operation, "CreateItems", config)
		require.Len(t, syncPlan.Response.RawFetches, 1, "contiguous same-subgraph mutation roots must merge into one fetch")

		fetch, ok := syncPlan.Response.RawFetches[0].Fetch.(*resolve.SingleFetch)
		require.True(t, ok)
		require.Contains(t, fetch.Input, "fragment ", "the upstream query must be minified for this test to be meaningful")
		return fetch.Input
	}

	assertOrder := func(t *testing.T, input string, order []string) {
		t.Helper()
		last := -1
		for _, alias := range order {
			idx := strings.Index(input, alias+": ")
			require.NotEqual(t, -1, idx, "alias %s not found in %s", alias, input)
			require.Greater(t, idx, last, "alias %s out of order in %s", alias, input)
			last = idx
		}
	}

	t.Run("flag on keeps document order", func(t *testing.T) {
		setFlag(t, &mondaytweaks.MergeContiguousMutationRootFields, true)
		setFlag(t, &mondaytweaks.PreserveMutationRootOrderInMinify, true)

		assertOrder(t, upstreamQuery(t), documentOrder)
	})

	t.Run("flag off sorts the root", func(t *testing.T) {
		setFlag(t, &mondaytweaks.MergeContiguousMutationRootFields, true)
		setFlag(t, &mondaytweaks.PreserveMutationRootOrderInMinify, false)

		assertOrder(t, upstreamQuery(t), sortedOrder)
	})
}
