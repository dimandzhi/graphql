package graphql_test

// An inline fragment without a type condition has the type it is in, without
// its list and non-null wrappers. Upstream keeps the wrappers: in a list or
// non-null field the fragment fails validation ("objects of type "Pet" can
// never be of type "[Pet]"").

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/dimandzhi/graphql"
	"github.com/dimandzhi/graphql/gqlerrors"
	"github.com/dimandzhi/graphql/testutil"
)

// inlineFragmentTestSchema has fields of a type, Pet { id name }, and of an
// interface, Named { name }, in every wrapping.
func inlineFragmentTestSchema(t *testing.T) graphql.Schema {
	t.Helper()
	named := graphql.NewInterface(graphql.InterfaceConfig{
		Name:   "Named",
		Fields: graphql.Fields{"name": {Type: graphql.String}},
	})
	pet := graphql.NewObject(graphql.ObjectConfig{
		Name:       "Pet",
		Interfaces: []*graphql.Interface{named},
		Fields:     graphql.Fields{"id": {Type: graphql.Int}, "name": {Type: graphql.String}},
		IsTypeOf:   func(graphql.IsTypeOfParams) bool { return true },
	})
	rex := m{"id": 1, "name": "Rex"}
	one := func(graphql.ResolveParams) (any, error) { return rex, nil }
	many := func(graphql.ResolveParams) (any, error) { return l{rex}, nil }
	nonNull := func(ttype graphql.Type) graphql.Output { return graphql.NewNonNull(ttype) }
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
			"object":            {Type: pet, Resolve: one},
			"objectNonNull":     {Type: nonNull(pet), Resolve: one},
			"list":              {Type: graphql.NewList(pet), Resolve: many},
			"listNonNull":       {Type: nonNull(graphql.NewList(nonNull(pet))), Resolve: many},
			"interfaces":        {Type: graphql.NewList(named), Resolve: many},
			"interfacesNonNull": {Type: nonNull(graphql.NewList(nonNull(named))), Resolve: many},
		}}),
		Types: []graphql.Type{pet},
	})
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func TestInlineFragmentWithoutTypeCondition(t *testing.T) {
	schema := inlineFragmentTestSchema(t)
	for _, field := range []struct {
		name string
		list bool
	}{
		{"object", false}, {"objectNonNull", false},
		{"list", true}, {"listNonNull", true}, {"interfaces", true}, {"interfacesNonNull", true},
	} {
		for _, tc := range []struct {
			selection string
			want      m
		}{
			{`{ ... { name } }`, m{"name": "Rex"}},
			{`{ ... { ... { name } } }`, m{"name": "Rex"}},
			{`{ ... { ... on Pet { id } } }`, m{"id": 1}},
			{`{ __typename ... @include(if: true) { name } }`, m{"__typename": "Pet", "name": "Rex"}},
			{`{ __typename ... @include(if: false) { name } }`, m{"__typename": "Pet"}},
			{`{ __typename ... @skip(if: false) { name } }`, m{"__typename": "Pet", "name": "Rex"}},
			{`{ __typename ... @skip(if: true) { name } }`, m{"__typename": "Pet"}},
		} {
			query := fmt.Sprintf(`{ %s %s }`, field.name, tc.selection)
			t.Run(query, func(t *testing.T) {
				result := graphql.Do(graphql.Params{Schema: schema, RequestString: query})
				if result.HasErrors() {
					t.Fatalf("unexpected errors: %v", result.Errors)
				}
				var want any = tc.want
				if field.list {
					want = l{tc.want}
				}
				if want := (m{field.name: want}); !reflect.DeepEqual(result.Data, want) {
					t.Fatalf("data:\n got %#v\nwant %#v", result.Data, want)
				}
			})
		}
	}
}

// The rules still report errors inside such a fragment.
func TestInlineFragmentWithoutTypeCondition_Rules(t *testing.T) {
	schema := inlineFragmentTestSchema(t)
	testutil.ExpectFailsRuleWithSchema(t, &schema, graphql.FieldsOnCorrectTypeRule,
		`{ listNonNull { ... { nope } } }`, []gqlerrors.FormattedError{
			testutil.RuleError(`Cannot query field "nope" on type "Pet". Did you mean "name"?`, 1, 23),
		})
	testutil.ExpectFailsRuleWithSchema(t, &schema, graphql.PossibleFragmentSpreadsRule,
		`{ listNonNull { ... { ... on Query { list { id } } } } }`, []gqlerrors.FormattedError{
			testutil.RuleError(`Fragment cannot be spread here as objects of type "Pet" can never be of type "Query".`, 1, 23),
		})
}
