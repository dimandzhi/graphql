package graphql_test

// A panic with a value that isn't an error (panic("boom")) becomes an error in
// the result, like a panic with an error; it used to crash the process (a type
// assertion to error in the deferred recover).

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/dimandzhi/graphql"
	"github.com/dimandzhi/graphql/gqlerrors"
)

func TestExtensionPanicWithNonError(t *testing.T) {
	for _, tc := range []struct {
		hook string
		set  func(ext *testExt)
	}{
		{"Init", func(ext *testExt) {
			ext.initFn = func(context.Context, *graphql.Params) context.Context { panic("boom") }
		}},
		{"ParseDidStart", func(ext *testExt) {
			ext.parseDidStartFn = func(context.Context) (context.Context, graphql.ParseFinishFunc) { panic("boom") }
		}},
		{"ParseFinishFunc", func(ext *testExt) {
			ext.parseDidStartFn = func(ctx context.Context) (context.Context, graphql.ParseFinishFunc) {
				return ctx, func(error) { panic("boom") }
			}
		}},
		{"ValidationDidStart", func(ext *testExt) {
			ext.validationDidStartFn = func(context.Context) (context.Context, graphql.ValidationFinishFunc) { panic("boom") }
		}},
		{"ValidationFinishFunc", func(ext *testExt) {
			ext.validationDidStartFn = func(ctx context.Context) (context.Context, graphql.ValidationFinishFunc) {
				return ctx, func([]gqlerrors.FormattedError) { panic("boom") }
			}
		}},
		{"ExecutionDidStart", func(ext *testExt) {
			ext.executionDidStartFn = func(context.Context) (context.Context, graphql.ExecutionFinishFunc) { panic("boom") }
		}},
		{"ExecutionFinishFunc", func(ext *testExt) {
			ext.executionDidStartFn = func(ctx context.Context) (context.Context, graphql.ExecutionFinishFunc) {
				return ctx, func(*graphql.Result) { panic("boom") }
			}
		}},
		{"GetResult", func(ext *testExt) {
			ext.hasResultFn = func() bool { return true }
			ext.getResultFn = func(context.Context) any { panic("boom") }
		}},
	} {
		t.Run(tc.hook, func(t *testing.T) {
			ext := newtestExt("testExt")
			tc.set(ext)
			schema := tinit(t)
			schema.AddExtensions(ext)
			result := graphql.Do(graphql.Params{Schema: schema, RequestString: `{ a }`})
			want := fmt.Sprintf("testExt.%s: boom", tc.hook)
			if !strings.Contains(fmt.Sprint(result.Errors), want) {
				t.Fatalf("want an error %q, got %v", want, result.Errors)
			}
		})
	}
}

func TestSubscribePanicWithNonError(t *testing.T) {
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
			"a": {Type: graphql.String},
		}}),
		Subscription: graphql.NewObject(graphql.ObjectConfig{Name: "Subscription", Fields: graphql.Fields{
			"s": {
				Type:      graphql.String,
				Subscribe: func(graphql.ResolveParams) (any, error) { panic("boom") },
			},
		}}),
	})
	if err != nil {
		t.Fatal(err)
	}
	var errs []gqlerrors.FormattedError
	for result := range graphql.Subscribe(graphql.Params{
		Schema:        schema,
		RequestString: `subscription { s }`,
		Context:       context.Background(),
	}) {
		errs = append(errs, result.Errors...)
	}
	if !strings.Contains(fmt.Sprint(errs), "boom") {
		t.Fatalf(`want an error "boom", got %v`, errs)
	}
}
