package graphql_test

// Tests of the fork's null support: the arguments a resolver gets for null, a
// value not given and a value, given in the query text (literals) and in
// variables.
//
// The rule (spec: Input Coercion, Coercing Variable Values, Coercing Field
// Arguments): null given is nil with its key present, whether given as a
// literal or in variables; a value not given gets its default, or is left out
// (no key). A null for a non-null type is an error.

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/dimandzhi/graphql"
	"github.com/dimandzhi/graphql/language/ast"
)

// null is the placeholder of a null (nil, key present) in the expectations,
// see nullShape.
const null = "<null>"

// nullShape replaces the nulls (nil) in resolver arguments by the placeholder
// null, so that a null shows apart from a missing key. An *ast.NullValue, the
// execution's internal null, must not reach resolvers.
func nullShape(v any) any {
	switch v := v.(type) {
	case nil:
		return null
	case *ast.NullValue:
		return "<*ast.NullValue: leaked to the resolver>"
	case map[string]any:
		m := make(map[string]any, len(v))
		for k, item := range v {
			m[k] = nullShape(item)
		}
		return m
	case []any:
		l := make([]any, len(v))
		for i, item := range v {
			l[i] = nullShape(item)
		}
		return l
	}
	return v
}

// nullTestSchema has fields that store the arguments their resolver got in
// *got.
//
//	enum Color { RED GREEN }  # values "red", "green"
//	input In { s: String, sd: String = "def", e: Color, ed: Color = GREEN, l: [Int], o: In, lo: [In] }
//	input InNN { nn: String!, lnn: [Int!] }
//	type Query {
//	  f(s: String, e: Color, l: [Int], o: In): String
//	  d(sd: String = "def", ed: Color = GREEN): String
//	  n(nn: String!, o: InNN): String
//	}
func nullTestSchema(t *testing.T, got *map[string]any) graphql.Schema {
	t.Helper()
	color := graphql.NewEnum(graphql.EnumConfig{
		Name: "Color",
		Values: graphql.EnumValueConfigMap{
			"RED":   {Value: "red"},
			"GREEN": {Value: "green"},
		},
	})
	var in *graphql.InputObject
	in = graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "In",
		Fields: (graphql.InputObjectConfigFieldMapThunk)(func() graphql.InputObjectConfigFieldMap {
			return graphql.InputObjectConfigFieldMap{
				"s":  {Type: graphql.String},
				"sd": {Type: graphql.String, DefaultValue: "def"},
				"e":  {Type: color},
				"ed": {Type: color, DefaultValue: "green"},
				"l":  {Type: graphql.NewList(graphql.Int)},
				"o":  {Type: in},
				"lo": {Type: graphql.NewList(in)},
			}
		}),
	})
	inNN := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "InNN",
		Fields: graphql.InputObjectConfigFieldMap{
			"nn":  {Type: graphql.NewNonNull(graphql.String)},
			"lnn": {Type: graphql.NewList(graphql.NewNonNull(graphql.Int))},
		},
	})
	resolve := func(p graphql.ResolveParams) (any, error) {
		*got = p.Args
		return "ok", nil
	}
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"f": {Type: graphql.String, Resolve: resolve, Args: graphql.FieldConfigArgument{
					"s": {Type: graphql.String},
					"e": {Type: color},
					"l": {Type: graphql.NewList(graphql.Int)},
					"o": {Type: in},
				}},
				"d": {Type: graphql.String, Resolve: resolve, Args: graphql.FieldConfigArgument{
					"sd": {Type: graphql.String, DefaultValue: "def"},
					"ed": {Type: color, DefaultValue: "green"},
				}},
				"n": {Type: graphql.String, Resolve: resolve, Args: graphql.FieldConfigArgument{
					"nn": {Type: graphql.NewNonNull(graphql.String)},
					"o":  {Type: inNN},
				}},
			},
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

// m is short for an argument map in the expectations.
type m = map[string]any

// l is short for a list in the expectations.
type l = []any

// in is the value of an In given {} plus fields: the defaults of In's fields
// with the fields.
func in(fields m) m {
	o := m{"sd": "def", "ed": "green"}
	maps.Copy(o, fields)
	return o
}

func TestNull_ResolverArguments(t *testing.T) {
	var got map[string]any
	schema := nullTestSchema(t, &got)

	for _, tc := range []struct {
		name    string
		query   string
		vars    map[string]any
		want    map[string]any
		wantErr string // a part of the error message, instead of want
	}{
		// Literals.
		{name: "literal scalar null", query: `{ f(s: null) }`, want: m{"s": null}},
		{name: "literal scalar value", query: `{ f(s: "x") }`, want: m{"s": "x"}},
		{name: "literal not given", query: `{ f }`, want: m{}},
		{name: "literal enum null", query: `{ f(e: null) }`, want: m{"e": null}},
		{name: "literal enum value", query: `{ f(e: RED) }`, want: m{"e": "red"}},
		{name: "literal list null", query: `{ f(l: null) }`, want: m{"l": null}},
		{name: "literal list item null", query: `{ f(l: [1, null]) }`, want: m{"l": l{1, null}}},
		{name: "literal defaults", query: `{ d }`, want: m{"sd": "def", "ed": "green"}},
		{name: "literal null instead of default", query: `{ d(sd: null, ed: null) }`, want: m{"sd": null, "ed": null}},
		{name: "literal object empty", query: `{ f(o: {}) }`, want: m{"o": in(nil)}},
		{
			name:  "literal object fields null",
			query: `{ f(o: {s: null, sd: null, e: null, ed: null, l: [null, 2]}) }`,
			want:  m{"o": m{"s": null, "sd": null, "e": null, "ed": null, "l": l{null, 2}}},
		},
		{
			name:  "literal object nested",
			query: `{ f(o: {o: {s: null}, lo: [{s: null}, null]}) }`,
			want:  m{"o": in(m{"o": in(m{"s": null}), "lo": l{in(m{"s": null}), null}})},
		},

		// Variables, top-level arguments.
		{name: "variable scalar null", query: `query ($s: String) { f(s: $s) }`, vars: m{"s": nil}, want: m{"s": null}},
		{name: "variable scalar not given", query: `query ($s: String) { f(s: $s) }`, vars: m{}, want: m{}},
		{name: "variable scalar value", query: `query ($s: String) { f(s: $s) }`, vars: m{"s": "x"}, want: m{"s": "x"}},
		{name: "variable enum null", query: `query ($e: Color) { f(e: $e) }`, vars: m{"e": nil}, want: m{"e": null}},
		{name: "variable enum not given", query: `query ($e: Color) { f(e: $e) }`, vars: m{}, want: m{}},
		{name: "variable enum value", query: `query ($e: Color) { f(e: $e) }`, vars: m{"e": "RED"}, want: m{"e": "red"}},
		{name: "variable list null", query: `query ($l: [Int]) { f(l: $l) }`, vars: m{"l": nil}, want: m{"l": null}},
		{name: "variable list item null", query: `query ($l: [Int]) { f(l: $l) }`, vars: m{"l": l{1, nil}}, want: m{"l": l{1, null}}},
		{
			name:  "variable null instead of default",
			query: `query ($sd: String, $ed: Color) { d(sd: $sd, ed: $ed) }`, vars: m{"sd": nil, "ed": nil},
			want: m{"sd": null, "ed": null},
		},
		{
			name:  "variable not given gives argument's default",
			query: `query ($sd: String, $ed: Color) { d(sd: $sd, ed: $ed) }`, vars: m{},
			want: m{"sd": "def", "ed": "green"},
		},
		{
			name:  "variable not given gives variable's default",
			query: `query ($sd: String = "v", $ed: Color = RED) { d(sd: $sd, ed: $ed) }`, vars: m{},
			want: m{"sd": "v", "ed": "red"},
		},
		{
			name:  "variable null instead of variable's default",
			query: `query ($sd: String = "v", $ed: Color = RED) { d(sd: $sd, ed: $ed) }`, vars: m{"sd": nil, "ed": nil},
			want: m{"sd": null, "ed": null},
		},
		{
			name:  "variable's default null",
			query: `query ($sd: String = null) { d(sd: $sd) }`, vars: m{},
			want: m{"sd": null, "ed": "green"},
		},

		// Variables, input object fields.
		{name: "variable object empty", query: `query ($o: In) { f(o: $o) }`, vars: m{"o": m{}}, want: m{"o": in(nil)}},
		{
			name:  "variable object fields null",
			query: `query ($o: In) { f(o: $o) }`,
			vars:  m{"o": m{"s": nil, "sd": nil, "e": nil, "ed": nil, "l": l{nil, 2}}},
			want:  m{"o": m{"s": null, "sd": null, "e": null, "ed": null, "l": l{null, 2}}},
		},
		{
			name:  "variable object fields values",
			query: `query ($o: In) { f(o: $o) }`,
			vars:  m{"o": m{"s": "x", "sd": "y", "e": "RED", "ed": "RED", "l": l{1}}},
			want:  m{"o": m{"s": "x", "sd": "y", "e": "red", "ed": "red", "l": l{1}}},
		},
		{
			name:  "variable object nested",
			query: `query ($o: In) { f(o: $o) }`,
			vars:  m{"o": m{"o": m{"s": nil}, "lo": l{m{"s": nil}, nil}}},
			want:  m{"o": in(m{"o": in(m{"s": null}), "lo": l{in(m{"s": null}), null}})},
		},

		// Variables inside literals.
		{
			name:  "literal object field variable null",
			query: `query ($s: String, $sd: String) { f(o: {s: $s, sd: $sd}) }`, vars: m{"s": nil, "sd": nil},
			want: m{"o": in(m{"s": null, "sd": null})},
		},
		{
			name:  "literal object field variable not given gives field's default",
			query: `query ($s: String, $sd: String) { f(o: {s: $s, sd: $sd}) }`, vars: m{},
			want: m{"o": in(nil)},
		},
		{
			name:  "literal list item variable null or not given",
			query: `query ($a: Int, $b: Int, $c: Int) { f(l: [$a, $b, $c]) }`, vars: m{"a": nil, "c": 3},
			want: m{"l": l{null, null, 3}},
		},

		// Already coerced nulls in variables (as from PlanCache's normalization).
		{
			name:  "variable already coerced null",
			query: `query ($s: String, $o: In) { f(s: $s, o: $o) }`,
			vars:  m{"s": &ast.NullValue{}, "o": m{"s": &ast.NullValue{}, "l": l{&ast.NullValue{}}}},
			want:  m{"s": null, "o": in(m{"s": null, "l": l{null}})},
		},
		{
			name:  "variable already coerced null for non-null",
			query: `query ($nn: String!) { n(nn: $nn) }`, vars: m{"nn": &ast.NullValue{}},
			wantErr: `Variable "$nn" of required type "String!" was not provided.`,
		},

		// Non-null.
		{
			name:    "literal non-null null",
			query:   `{ n(nn: null) }`,
			wantErr: `Argument "nn" has invalid value null.` + "\n" + `Expected "String!", found null.`,
		},
		{
			name:    "literal non-null field null",
			query:   `{ n(nn: "x", o: {nn: null}) }`,
			wantErr: `In field "nn": Expected "String!", found null.`,
		},
		{
			name:    "literal non-null list item null",
			query:   `{ n(nn: "x", o: {nn: "y", lnn: [1, null]}) }`,
			wantErr: `In field "lnn": In element #1: Expected "Int!", found null.`,
		},
		{
			name:  "variable non-null null",
			query: `query ($nn: String!) { n(nn: $nn) }`, vars: m{"nn": nil},
			wantErr: `Variable "$nn" of required type "String!" was not provided.`,
		},
		{
			name:  "variable non-null not given",
			query: `query ($nn: String!) { n(nn: $nn) }`, vars: m{},
			wantErr: `Variable "$nn" of required type "String!" was not provided.`,
		},
		{
			name:  "variable non-null field null",
			query: `query ($o: InNN) { n(nn: "x", o: $o) }`, vars: m{"o": m{"nn": nil}},
			wantErr: `In field "nn": Expected "String!", found null.`,
		},
		{
			name:  "variable non-null list item null",
			query: `query ($o: InNN) { n(nn: "x", o: $o) }`, vars: m{"o": m{"nn": "y", "lnn": l{1, nil}}},
			wantErr: `In field "lnn": In element #1: Expected "Int!", found null.`,
		},

		// A nullable variable with a default may be used for a non-null type
		// (validation); given null, it's an execution error.
		{
			name:  "nullable variable with default for non-null argument, value",
			query: `query ($v: String = "x") { n(nn: $v) }`, vars: m{"v": "y"},
			want: m{"nn": "y"},
		},
		{
			name:  "nullable variable with default for non-null argument, not given",
			query: `query ($v: String = "x") { n(nn: $v) }`, vars: m{},
			want: m{"nn": "x"},
		},
		{
			name:  "nullable variable with default for non-null argument, null",
			query: `query ($v: String = "x") { n(nn: $v) }`, vars: m{"v": nil},
			wantErr: `Variable "$v" used for non-null type "String!" must not be null.`,
		},
		{
			name:  "nullable variable with default for non-null field, null",
			query: `query ($v: String = "x") { n(nn: "a", o: {nn: $v}) }`, vars: m{"v": nil},
			wantErr: `Variable "$v" used for non-null type "String!" must not be null.`,
		},
		{
			name:  "nullable variable with default for non-null list item, null",
			query: `query ($v: Int = 1) { n(nn: "a", o: {nn: "b", lnn: [2, $v]}) }`, vars: m{"v": nil},
			wantErr: `Variable "$v" used for non-null type "Int!" must not be null.`,
		},
		{
			name:  "nullable variable with default for non-null directive argument, null",
			query: `query ($b: Boolean = false) { f @skip(if: $b) }`, vars: m{"b": nil},
			wantErr: `Variable "$b" used for non-null type "Boolean!" must not be null.`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got = nil
			result := graphql.Do(graphql.Params{Schema: schema, RequestString: tc.query, VariableValues: tc.vars})
			if tc.wantErr != "" {
				if !result.HasErrors() {
					t.Fatalf("want error %q, got none, args %#v", tc.wantErr, nullShape(got))
				}
				if msg := fmt.Sprint(result.Errors); !strings.Contains(msg, tc.wantErr) {
					t.Fatalf("want error %q, got %s", tc.wantErr, msg)
				}
				return
			}
			if result.HasErrors() {
				t.Fatalf("unexpected errors: %v", result.Errors)
			}
			if shape := nullShape(got); !reflect.DeepEqual(shape, tc.want) {
				t.Fatalf("resolver arguments:\n got %#v\nwant %#v", shape, tc.want)
			}
		})
	}
}

// The same operation gives resolvers the same arguments through the query
// text and through variables.
func TestNull_LiteralsAndVariablesAgree(t *testing.T) {
	var got map[string]any
	schema := nullTestSchema(t, &got)
	run := func(query string, vars map[string]any) any {
		t.Helper()
		got = nil
		if result := graphql.Do(graphql.Params{Schema: schema, RequestString: query, VariableValues: vars}); result.HasErrors() {
			t.Fatalf("%s: unexpected errors: %v", query, result.Errors)
		}
		return nullShape(got)
	}
	for _, tc := range []struct {
		literal string
		vars    map[string]any
	}{
		{`{s: null}`, m{"s": nil}},
		{`{s: "x", sd: null, e: null}`, m{"s": "x", "sd": nil, "e": nil}},
		{`{}`, m{}},
		{`{l: [1, null], ed: RED}`, m{"l": l{1, nil}, "ed": "RED"}},
		{`{o: {s: null, o: {}}, lo: [null, {e: null}]}`, m{"o": m{"s": nil, "o": m{}}, "lo": l{nil, m{"e": nil}}}},
	} {
		literal := run(`{ f(o: `+tc.literal+`) }`, nil)
		variables := run(`query ($o: In) { f(o: $o) }`, m{"o": tc.vars})
		if !reflect.DeepEqual(literal, variables) {
			t.Errorf("%s:\n  literal %#v\nvariables %#v", tc.literal, literal, variables)
		}
	}
}

// A null argument encodes as JSON null.
func TestNull_JSON(t *testing.T) {
	var got map[string]any
	schema := nullTestSchema(t, &got)
	if result := graphql.Do(graphql.Params{Schema: schema, RequestString: `{ f(s: null, l: [1, null], o: {s: null}) }`}); result.HasErrors() {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"l":[1,null],"o":{"ed":"green","s":null,"sd":"def"},"s":null}`
	if string(b) != want {
		t.Fatalf("JSON:\n got %s\nwant %s", b, want)
	}
}

// A variable given null for a non-null type is a field error: the field is
// null, the error has the variable's location and the field's path.
func TestNull_NonNullVariableNullIsFieldError(t *testing.T) {
	var got map[string]any
	schema := nullTestSchema(t, &got)
	result := graphql.Do(graphql.Params{
		Schema:         schema,
		RequestString:  `query ($v: String = "x") { f n(nn: $v) }`,
		VariableValues: m{"v": nil},
	})
	if want := (m{"f": "ok", "n": nil}); !reflect.DeepEqual(result.Data, want) {
		t.Fatalf("data: got %#v, want %#v", result.Data, want)
	}
	if len(result.Errors) != 1 {
		t.Fatalf("want 1 error, got %v", result.Errors)
	}
	err := result.Errors[0]
	if len(err.Locations) != 1 || err.Locations[0].Line != 1 || err.Locations[0].Column != 36 {
		t.Errorf("locations: got %#v, want line 1 column 36 ($v)", err.Locations)
	}
	if !reflect.DeepEqual(err.Path, []any{"n"}) {
		t.Errorf("path: got %#v, want [n]", err.Path)
	}
}

// ResolveInfo.VariableValues has nulls as nil too: a variable given null has
// its key with nil, one not given ($n) has no key.
func TestNull_ResolveInfoVariableValues(t *testing.T) {
	var vars map[string]any
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{"f": {
			Type: graphql.String,
			Args: graphql.FieldConfigArgument{"s": {Type: graphql.String}, "l": {Type: graphql.NewList(graphql.Int)}},
			Resolve: func(p graphql.ResolveParams) (any, error) {
				vars = p.Info.VariableValues
				return "ok", nil
			},
		}},
	})})
	if err != nil {
		t.Fatal(err)
	}
	result := graphql.Do(graphql.Params{
		Schema:         schema,
		RequestString:  `query ($s: String, $l: [Int], $n: String) { f(s: $s, l: $l) g: f(s: $n) }`,
		VariableValues: m{"s": nil, "l": l{1, nil}},
	})
	if result.HasErrors() {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	if want := (m{"s": null, "l": l{1, null}}); !reflect.DeepEqual(nullShape(vars), want) {
		t.Fatalf("VariableValues: got %#v, want %#v", nullShape(vars), want)
	}
}
