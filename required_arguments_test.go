package graphql_test

// Tests of the fork's required arguments, input fields and variables, as the
// June 2018 edition of the spec (unchanged up to September 2026): a non-null
// argument or input field with a default is optional (it gets its default); a
// non-null variable may have a default; a nullable variable may be used for a
// non-null type if the variable has a non-null default or the argument or input
// field has a default. A non-null type never gets null.

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/dimandzhi/graphql"
	"github.com/dimandzhi/graphql/gqlerrors"
	"github.com/dimandzhi/graphql/testutil"
)

// requiredTestSchema has fields that store the arguments their resolver got in
// *got.
//
//	input InD { nn: String! = "d", o: InD2 }
//	input InD2 { nn: Int! = 2 }
//	input InReq { req: String! }
//	directive @opt(arg: Int! = 1) on FIELD
//	directive @req(arg: Int!) on FIELD
//	type Query {
//	  get(limit: Int! = 1000, cursor: String! = "", o: InD): String
//	  req(req: Int!): String
//	  r(o: InReq): String
//	  list(ids: [Int!] = [1]): String
//	}
func requiredTestSchema(t *testing.T, got *map[string]any) graphql.Schema {
	t.Helper()
	inD2 := graphql.NewInputObject(graphql.InputObjectConfig{Name: "InD2", Fields: graphql.InputObjectConfigFieldMap{
		"nn": {Type: graphql.NewNonNull(graphql.Int), DefaultValue: 2},
	}})
	inD := graphql.NewInputObject(graphql.InputObjectConfig{Name: "InD", Fields: graphql.InputObjectConfigFieldMap{
		"nn": {Type: graphql.NewNonNull(graphql.String), DefaultValue: "d"},
		"o":  {Type: inD2},
	}})
	inReq := graphql.NewInputObject(graphql.InputObjectConfig{Name: "InReq", Fields: graphql.InputObjectConfigFieldMap{
		"req": {Type: graphql.NewNonNull(graphql.String)},
	}})
	resolve := func(p graphql.ResolveParams) (any, error) {
		*got = p.Args
		return "ok", nil
	}
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"get": {Type: graphql.String, Resolve: resolve, Args: graphql.FieldConfigArgument{
					"limit":  {Type: graphql.NewNonNull(graphql.Int), DefaultValue: 1000},
					"cursor": {Type: graphql.NewNonNull(graphql.String), DefaultValue: ""},
					"o":      {Type: inD},
				}},
				"req": {Type: graphql.String, Resolve: resolve, Args: graphql.FieldConfigArgument{
					"req": {Type: graphql.NewNonNull(graphql.Int)},
				}},
				"list": {Type: graphql.String, Resolve: resolve, Args: graphql.FieldConfigArgument{
					"ids": {Type: graphql.NewList(graphql.NewNonNull(graphql.Int)), DefaultValue: []any{1}},
				}},
				"r": {Type: graphql.String, Resolve: resolve, Args: graphql.FieldConfigArgument{
					"o": {Type: inReq},
				}},
			},
		}),
		Directives: append(slices.Clone(graphql.SpecifiedDirectives),
			graphql.NewDirective(graphql.DirectiveConfig{
				Name:      "opt",
				Locations: []string{graphql.DirectiveLocationField},
				Args:      graphql.FieldConfigArgument{"arg": {Type: graphql.NewNonNull(graphql.Int), DefaultValue: 1}},
			}),
			graphql.NewDirective(graphql.DirectiveConfig{
				Name:      "req",
				Locations: []string{graphql.DirectiveLocationField},
				Args:      graphql.FieldConfigArgument{"arg": {Type: graphql.NewNonNull(graphql.Int)}},
			}),
		),
	})
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func TestRequired_Arguments(t *testing.T) {
	var got map[string]any
	schema := requiredTestSchema(t, &got)
	defaults := func(args m) m {
		a := m{"limit": 1000, "cursor": ""}
		for k, v := range args {
			a[k] = v
		}
		return a
	}
	const mustNotBeNull = `used for non-null type "%v" must not be null.`

	for _, tc := range []struct {
		name    string
		query   string
		vars    map[string]any
		want    map[string]any
		wantErr string // a part of the error message, instead of want
	}{
		// Non-null arguments with a default are optional.
		{name: "argument with default not given", query: `{ get }`, want: defaults(nil)},
		{name: "argument with default given", query: `{ get(limit: 5) }`, want: defaults(m{"limit": 5})},
		{name: "argument with default given null", query: `{ get(limit: null) }`, wantErr: `Expected "Int!", found null.`},
		{
			name: "argument without default not given", query: `{ req }`,
			wantErr: `Field "req" argument "req" of type "Int!" is required but not provided.`,
		},

		// A nullable variable for a non-null argument with a default.
		{
			name:  "nullable variable for argument with default, not given",
			query: `query ($l: Int) { get(limit: $l) }`, vars: m{},
			want: defaults(nil),
		},
		{
			name:  "nullable variable for argument with default, null",
			query: `query ($l: Int) { get(limit: $l) }`, vars: m{"l": nil},
			wantErr: fmt.Sprintf(`Variable "$l" `+mustNotBeNull, "Int!"),
		},
		{
			name:  "nullable variable for argument with default, value",
			query: `query ($l: Int) { get(limit: $l) }`, vars: m{"l": 5},
			want: defaults(m{"limit": 5}),
		},
		{
			name:  "nullable variable for argument without default",
			query: `query ($v: Int) { req(req: $v) }`, vars: m{"v": 5},
			wantErr: `Variable "$v" of type "Int" used in position expecting type "Int!".`,
		},

		// A nullable variable with a default for a non-null argument.
		{
			name:  "nullable variable with default for argument without default, not given",
			query: `query ($v: Int = 3) { req(req: $v) }`, vars: m{},
			want: m{"req": 3},
		},
		{
			name:  "nullable variable with default for argument without default, null",
			query: `query ($v: Int = 3) { req(req: $v) }`, vars: m{"v": nil},
			wantErr: fmt.Sprintf(`Variable "$v" `+mustNotBeNull, "Int!"),
		},
		{
			// Only a non-null variable default allows it.
			name:  "nullable variable with default null for argument without default",
			query: `query ($v: Int = null) { req(req: $v) }`, vars: m{"v": 5},
			wantErr: `Variable "$v" of type "Int" used in position expecting type "Int!".`,
		},
		{
			// The argument's default allows it; the variable's default null is null.
			name:  "nullable variable with default null for argument with default, not given",
			query: `query ($v: Int = null) { get(limit: $v) }`, vars: m{},
			wantErr: fmt.Sprintf(`Variable "$v" `+mustNotBeNull, "Int!"),
		},

		// A non-null variable with a default.
		{
			name:  "non-null variable with default, not given",
			query: `query ($l: Int! = 7) { get(limit: $l) }`, vars: m{},
			want: defaults(m{"limit": 7}),
		},
		{
			name:  "non-null variable with default, value",
			query: `query ($l: Int! = 7) { get(limit: $l) }`, vars: m{"l": 8},
			want: defaults(m{"limit": 8}),
		},
		{
			name:  "non-null variable with default, null",
			query: `query ($l: Int! = 7) { get(limit: $l) }`, vars: m{"l": nil},
			wantErr: `Variable "$l" of required type "Int!" was not provided.`,
		},
		{
			name:  "non-null variable with default null",
			query: `query ($l: Int! = null) { get(limit: $l) }`, vars: m{},
			wantErr: `Variable "$l" has invalid default value: null.`,
		},

		// Non-null input object fields with a default are optional.
		{name: "literal field with default not given", query: `{ get(o: {}) }`, want: defaults(m{"o": m{"nn": "d"}})},
		{
			name: "literal nested field with default not given", query: `{ get(o: {o: {}}) }`,
			want: defaults(m{"o": m{"nn": "d", "o": m{"nn": 2}}}),
		},
		{
			name: "literal field with default given null", query: `{ get(o: {nn: null}) }`,
			wantErr: `In field "nn": Expected "String!", found null.`,
		},
		{
			name: "literal field without default not given", query: `{ r(o: {}) }`,
			wantErr: `In field "req": Expected "String!", found null.`,
		},
		{
			name:  "nullable variable for field with default, not given",
			query: `query ($s: String) { get(o: {nn: $s}) }`, vars: m{},
			want: defaults(m{"o": m{"nn": "d"}}),
		},
		{
			name:  "nullable variable for field with default, null",
			query: `query ($s: String) { get(o: {nn: $s}) }`, vars: m{"s": nil},
			wantErr: fmt.Sprintf(`Variable "$s" `+mustNotBeNull, "String!"),
		},
		{
			name:  "nullable variable for field with default, value",
			query: `query ($s: String) { get(o: {nn: $s}) }`, vars: m{"s": "x"},
			want: defaults(m{"o": m{"nn": "x"}}),
		},
		{
			name:  "nullable variable for nested field with default, not given",
			query: `query ($i: Int) { get(o: {o: {nn: $i}}) }`, vars: m{},
			want: defaults(m{"o": m{"nn": "d", "o": m{"nn": 2}}}),
		},
		{
			name:  "nullable variable for field without default",
			query: `query ($s: String) { r(o: {req: $s}) }`, vars: m{"s": "x"},
			wantErr: `Variable "$s" of type "String" used in position expecting type "String!".`,
		},
		{
			name:  "variable object, field with default not given",
			query: `query ($o: InD) { get(o: $o) }`, vars: m{"o": m{}},
			want: defaults(m{"o": m{"nn": "d"}}),
		},
		{
			name:  "variable object, nested field with default not given",
			query: `query ($o: InD) { get(o: $o) }`, vars: m{"o": m{"o": m{}}},
			want: defaults(m{"o": m{"nn": "d", "o": m{"nn": 2}}}),
		},
		{
			name:  "variable object, field with default given null",
			query: `query ($o: InD) { get(o: $o) }`, vars: m{"o": m{"nn": nil}},
			wantErr: `In field "nn": Expected "String!", found null.`,
		},
		{
			name:  "variable object, field without default not given",
			query: `query ($o: InReq) { r(o: $o) }`, vars: m{"o": m{}},
			wantErr: `In field "req": Expected "String!", found null.`,
		},

		// Directive arguments.
		{name: "directive argument with default not given", query: `{ get @opt }`, want: defaults(nil)},
		{
			name: "directive argument without default not given", query: `{ get @req }`,
			wantErr: `Directive "@req" argument "arg" of type "Int!" is required but not provided.`,
		},
		{
			name:  "nullable variable for directive argument with default",
			query: `query ($a: Int) { get @opt(arg: $a) }`, vars: m{},
			want: defaults(nil),
		},
		{
			name:  "nullable variable for directive argument without default",
			query: `query ($a: Int) { get @req(arg: $a) }`, vars: m{"a": 1},
			wantErr: `Variable "$a" of type "Int" used in position expecting type "Int!".`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got = nil
			result := graphql.Do(graphql.Params{Schema: schema, RequestString: tc.query, VariableValues: tc.vars})
			if tc.wantErr != "" {
				if !result.HasErrors() {
					t.Fatalf("want error %q, got none, args %#v", tc.wantErr, got)
				}
				if msg := fmt.Sprint(result.Errors); !strings.Contains(msg, tc.wantErr) {
					t.Fatalf("want error %q, got %s", tc.wantErr, msg)
				}
				return
			}
			if result.HasErrors() {
				t.Fatalf("unexpected errors: %v", result.Errors)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("resolver arguments:\n got %#v\nwant %#v", got, tc.want)
			}
		})
	}
}

// The rules on their own (as graphql-js's ProvidedRequiredArguments,
// VariablesInAllowedPosition and ValuesOfCorrectType tests).
func TestRequired_Rules(t *testing.T) {
	var got map[string]any
	schema := requiredTestSchema(t, &got)
	passes := func(rule graphql.ValidationRuleFn, query string) {
		t.Helper()
		testutil.ExpectPassesRuleWithSchema(t, &schema, rule, query)
	}
	fails := func(rule graphql.ValidationRuleFn, query, message string, locations ...int) {
		t.Helper()
		testutil.ExpectFailsRuleWithSchema(t, &schema, rule, query, []gqlerrors.FormattedError{
			testutil.RuleError(message, locations...),
		})
	}

	required := graphql.ProvidedNonNullArgumentsRule
	passes(required, `{ get }`)
	passes(required, `{ get @opt }`)
	passes(required, `{ list }`)
	fails(required, `{ req }`, `Field "req" argument "req" of type "Int!" is required but not provided.`, 1, 3)
	fails(required, `{ get @req }`, `Directive "@req" argument "arg" of type "Int!" is required but not provided.`, 1, 7)

	position := graphql.VariablesInAllowedPositionRule
	passes(position, `query ($l: Int) { get(limit: $l) }`)        // the argument's default
	passes(position, `query ($v: Int = 3) { req(req: $v) }`)      // the variable's non-null default
	passes(position, `query ($l: Int = null) { get(limit: $l) }`) // the argument's default
	passes(position, `query ($s: String) { get(o: {nn: $s}) }`)   // the input field's default
	passes(position, `query ($i: Int) { get(o: {o: {nn: $i}}) }`) // a nested input field's default
	passes(position, `query ($a: Int) { get @opt(arg: $a) }`)     // the directive argument's default
	passes(position, `query ($l: Int! = 7) { get(limit: $l) }`)   // non-null
	passes(position, `query ($ids: [Int!]) { list(ids: $ids) }`)  // nullable for nullable
	fails(position, `query ($v: Int = null) { req(req: $v) }`,
		`Variable "$v" of type "Int" used in position expecting type "Int!".`, 1, 8, 1, 35)
	fails(position, `query ($v: Int) { req(req: $v) }`,
		`Variable "$v" of type "Int" used in position expecting type "Int!".`, 1, 8, 1, 28)
	fails(position, `query ($s: String) { r(o: {req: $s}) }`,
		`Variable "$s" of type "String" used in position expecting type "String!".`, 1, 8, 1, 33)
	fails(position, `query ($a: Int) { get @req(arg: $a) }`,
		`Variable "$a" of type "Int" used in position expecting type "Int!".`, 1, 8, 1, 33)
	// A list item has no default, even if the list argument has one.
	fails(position, `query ($i: Int) { list(ids: [$i]) }`,
		`Variable "$i" of type "Int" used in position expecting type "Int!".`, 1, 8, 1, 30)

	values := graphql.ArgumentsOfCorrectTypeRule
	passes(values, `{ get(o: {}) }`)
	passes(values, `{ get(o: {o: {}}) }`)
	fails(values, `{ r(o: {}) }`,
		`Argument "o" has invalid value {}.`+"\n"+`In field "req": Expected "String!", found null.`, 1, 8)
	fails(values, `{ get(o: {nn: null}) }`,
		`Argument "o" has invalid value {nn: null}.`+"\n"+`In field "nn": Expected "String!", found null.`, 1, 10)
}
