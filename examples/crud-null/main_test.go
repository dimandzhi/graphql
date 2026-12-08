package main

import (
	"reflect"
	"testing"

	"github.com/dimandzhi/graphql"
)

func TestUpdateWithNull(t *testing.T) {
	products = nil
	initProductsData(&products)

	for _, tc := range []struct {
		mutation string
		want     map[string]any
	}{
		{
			// Arguments not given are kept.
			`mutation { update(id: 1, name: "Chicha") { name info price } }`,
			map[string]any{"name": "Chicha", "info": products[0].Info, "price": products[0].Price},
		},
		{
			// Arguments given null are cleared.
			`mutation { update(id: 1, info: null, price: null) { name info price } }`,
			map[string]any{"name": "Chicha", "info": nil, "price": nil},
		},
	} {
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: tc.mutation})
		if result.HasErrors() {
			t.Fatalf("%s: unexpected errors: %v", tc.mutation, result.Errors)
		}
		got := result.Data.(map[string]any)["update"]
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s:\n got %#v\nwant %#v", tc.mutation, got, tc.want)
		}
	}
}
