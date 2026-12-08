package parser

// Tests of the fork's null literal.

import (
	"testing"

	"github.com/dimandzhi/graphql/language/ast"
	"github.com/dimandzhi/graphql/language/kinds"
)

func TestParser_NullValue(t *testing.T) {
	doc, err := Parse(ParseParams{
		Source: `query ($v: String = null) { f(a: null, l: [1, null], o: {x: null}, e: NULL_IS_A_NAME_HERE) }`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	op := doc.Definitions[0].(*ast.OperationDefinition)

	isNull := func(what string, v ast.Value, start, end int) {
		t.Helper()
		null, ok := v.(*ast.NullValue)
		if !ok {
			t.Fatalf("%s: want *ast.NullValue, got %#v", what, v)
		}
		if null.Kind != kinds.NullValue || null.GetValue() != nil {
			t.Fatalf("%s: want kind %q and value nil, got %q and %#v", what, kinds.NullValue, null.Kind, null.GetValue())
		}
		if null.Loc == nil || null.Loc.Start != start || null.Loc.End != end {
			t.Fatalf("%s: want location %d-%d, got %#v", what, start, end, null.Loc)
		}
	}

	isNull("variable default", op.VariableDefinitions[0].DefaultValue, 20, 24)
	args := op.SelectionSet.Selections[0].(*ast.Field).Arguments
	isNull("argument", args[0].Value, 33, 37)
	isNull("list item", args[1].Value.(*ast.ListValue).Values[1], 46, 50)
	isNull("object field", args[2].Value.(*ast.ObjectValue).Fields[0].Value, 60, 64)
	if enum, ok := args[3].Value.(*ast.EnumValue); !ok || enum.Value != "NULL_IS_A_NAME_HERE" {
		t.Fatalf("enum value: want *ast.EnumValue, got %#v", args[3].Value)
	}
}

func TestParser_NullAsName(t *testing.T) {
	for _, source := range []string{
		`{ f(a: $null) }`,        // a variable named null is fine
		`{ null }`,               // a field named null is fine
		`query null { f(a: 1) }`, // an operation named null is fine
	} {
		if _, err := Parse(ParseParams{Source: source}); err != nil {
			t.Errorf("%s: unexpected error: %v", source, err)
		}
	}
}
