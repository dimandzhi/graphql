package graphql_test

// Tests of the fork's introspection defaultValue: a default value given as
// *ast.StringValue is shown as its text, as is, e.g. a database default
// expression. Any other default value is printed as a GraphQL literal.

import (
	"reflect"
	"testing"

	"github.com/dimandzhi/graphql"
	"github.com/dimandzhi/graphql/language/ast"
)

func TestIntrospection_DefaultValueFromASTStringValue(t *testing.T) {
	var got map[string]any
	input := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "In",
		Fields: graphql.InputObjectConfigFieldMap{
			"expr":  {Type: graphql.String, DefaultValue: &ast.StringValue{Value: "now()"}},
			"plain": {Type: graphql.String, DefaultValue: "now()"},
			"int":   {Type: graphql.Int, DefaultValue: 7},
			"none":  {Type: graphql.String},
		},
	})
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"f": {
					Type: graphql.String,
					Args: graphql.FieldConfigArgument{
						"expr":  {Type: graphql.String, DefaultValue: &ast.StringValue{Value: "now()"}},
						"plain": {Type: graphql.String, DefaultValue: "now()"},
						"int":   {Type: graphql.Int, DefaultValue: 7},
						"none":  {Type: graphql.String},
						"in":    {Type: input},
					},
					Resolve: func(p graphql.ResolveParams) (any, error) {
						got = p.Args
						return "ok", nil
					},
				},
			},
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	result := graphql.Do(graphql.Params{Schema: schema, RequestString: `{
		query: __type(name: "Query") { fields { args { name defaultValue } } }
		in: __type(name: "In") { inputFields { name defaultValue } }
	}`})
	if result.HasErrors() {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	defaults := map[string]any{}
	data := result.Data.(map[string]any)
	for _, arg := range data["query"].(map[string]any)["fields"].([]any)[0].(map[string]any)["args"].([]any) {
		arg := arg.(map[string]any)
		defaults["f."+arg["name"].(string)] = arg["defaultValue"]
	}
	for _, field := range data["in"].(map[string]any)["inputFields"].([]any) {
		field := field.(map[string]any)
		defaults["In."+field["name"].(string)] = field["defaultValue"]
	}
	want := map[string]any{
		"f.expr": "now()", "f.plain": `"now()"`, "f.int": "7", "f.none": nil, "f.in": nil,
		"In.expr": "now()", "In.plain": `"now()"`, "In.int": "7", "In.none": nil,
	}
	if !reflect.DeepEqual(defaults, want) {
		t.Fatalf("defaultValue:\n got %#v\nwant %#v", defaults, want)
	}

	// A resolver gets such a default as it is given: the *ast.StringValue.
	if result := graphql.Do(graphql.Params{Schema: schema, RequestString: `{ f(in: {}) }`}); result.HasErrors() {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	if v, ok := got["expr"].(*ast.StringValue); !ok || v.Value != "now()" {
		t.Fatalf(`argument "expr": want *ast.StringValue "now()", got %#v`, got["expr"])
	}
	if v, ok := got["in"].(map[string]any)["expr"].(*ast.StringValue); !ok || v.Value != "now()" {
		t.Fatalf(`field "in.expr": want *ast.StringValue "now()", got %#v`, got["in"])
	}
}
