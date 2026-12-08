package graphql_test

// Introspection's defaultValue is the default value as a GraphQL literal, by
// the argument's or input field's type: lists, input objects, enum values by
// name, null. Upstream passed the argument instead of its type, so a list
// default was printed as Go text in a string ("[1 2 3]").

import (
	"testing"

	"github.com/dimandzhi/graphql"
	"github.com/dimandzhi/graphql/language/ast"
)

func TestIntrospection_DefaultValueLiterals(t *testing.T) {
	color := graphql.NewEnum(graphql.EnumConfig{Name: "Color", Values: graphql.EnumValueConfigMap{
		"RED":   {Value: "red"},
		"GREEN": {Value: 2},
	}})
	in := graphql.NewInputObject(graphql.InputObjectConfig{Name: "In", Fields: graphql.InputObjectConfigFieldMap{
		"a": {Type: graphql.Int},
		"s": {Type: graphql.String},
		"l": {Type: graphql.NewList(graphql.Int), DefaultValue: []any{1, nil}},
		"e": {Type: color, DefaultValue: 2},
	}})
	int64Scalar := graphql.NewScalar(graphql.ScalarConfig{
		Name:       "Int64",
		Serialize:  func(v any) any { return v.(int64) },
		ParseValue: func(v any) any { return v },
	})
	cases := []struct {
		name         string
		ttype        graphql.Input
		defaultValue any
		want         any
	}{
		{"int", graphql.Int, 7, "7"},
		{"nonNullInt", graphql.NewNonNull(graphql.Int), 3, "3"},
		{"floatIntegral", graphql.Float, 1, "1"},
		{"float", graphql.Float, 1.5, "1.5"},
		{"string", graphql.String, `now() "x"`, `"now() \"x\""`},
		{"boolean", graphql.Boolean, false, "false"},
		{"idInteger", graphql.ID, "123", "123"},
		{"idString", graphql.ID, "abc", `"abc"`},
		{"enum", color, "red", "RED"},
		{"enumNotString", color, 2, "GREEN"},
		{"customScalar", int64Scalar, int64(5), "5"},
		{"list", graphql.NewList(graphql.Int), []any{1, 2, 3}, "[1, 2, 3]"},
		{"listTyped", graphql.NewList(graphql.Int), []int{1, 2}, "[1, 2]"},
		{"listOfOne", graphql.NewList(graphql.Int), 5, "5"},
		{"listNullItem", graphql.NewList(graphql.String), []any{"a", nil}, `["a", null]`},
		{"listEnums", graphql.NewList(color), []any{"red", 2}, "[RED, GREEN]"},
		{"object", in, map[string]any{"a": 1, "s": nil}, "{a: 1, s: null}"},
		{"listObjects", graphql.NewList(in), []any{map[string]any{"a": 1}}, "[{a: 1}]"},
		{"null", graphql.String, ast.NewNullValue(&ast.NullValue{}), "null"},
		{"none", graphql.String, nil, nil},
	}
	args := graphql.FieldConfigArgument{}
	for _, c := range cases {
		args[c.name] = &graphql.ArgumentConfig{Type: c.ttype, DefaultValue: c.defaultValue}
	}
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"f": {Type: graphql.String, Args: args, Resolve: func(graphql.ResolveParams) (any, error) { return "ok", nil }},
			"g": {Type: graphql.String, Args: graphql.FieldConfigArgument{"in": {Type: in}}},
		},
	})})
	if err != nil {
		t.Fatal(err)
	}
	result := graphql.Do(graphql.Params{Schema: schema, RequestString: `{
		query: __type(name: "Query") { fields { name args { name defaultValue } } }
		in: __type(name: "In") { inputFields { name defaultValue } }
	}`})
	if result.HasErrors() {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	data := result.Data.(map[string]any)
	got := map[string]any{}
	for _, field := range data["query"].(map[string]any)["fields"].([]any) {
		if field.(map[string]any)["name"] != "f" {
			continue
		}
		for _, arg := range field.(map[string]any)["args"].([]any) {
			arg := arg.(map[string]any)
			got[arg["name"].(string)] = arg["defaultValue"]
		}
	}
	for _, c := range cases {
		if got[c.name] != c.want {
			t.Errorf("%s: defaultValue %#v, want %#v", c.name, got[c.name], c.want)
		}
	}

	// Input object fields.
	want := map[string]any{"a": nil, "s": nil, "l": "[1, null]", "e": "GREEN"}
	for _, field := range data["in"].(map[string]any)["inputFields"].([]any) {
		field := field.(map[string]any)
		if name := field["name"].(string); field["defaultValue"] != want[name] {
			t.Errorf("In.%s: defaultValue %#v, want %#v", name, field["defaultValue"], want[name])
		}
	}
}
