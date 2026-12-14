package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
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

func TestServeGraphQL(t *testing.T) {
	products = nil
	initProductsData(&products)
	server := httptest.NewServer(http.HandlerFunc(serveGraphQL))
	defer server.Close()

	decode := func(resp *http.Response, err error) any {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var result struct {
			Data   map[string]any
			Errors []any
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		if len(result.Errors) > 0 {
			t.Fatalf("unexpected errors: %v", result.Errors)
		}
		return result.Data
	}

	// GET, the query in the URL.
	got := decode(http.Get(server.URL + "?query=" + url.QueryEscape(`{ product(id: 1) { name } }`)))
	if want := (map[string]any{"product": map[string]any{"name": products[0].Name}}); !reflect.DeepEqual(got, want) {
		t.Fatalf("GET: got %#v, want %#v", got, want)
	}

	// POST, null in variables clears the argument's field.
	body := `{"query": "mutation ($id: Int!, $info: String) { update(id: $id, info: $info) { info } }",
		"variables": {"id": 1, "info": null}}`
	got = decode(http.Post(server.URL, "application/json", strings.NewReader(body)))
	if want := (map[string]any{"update": map[string]any{"info": nil}}); !reflect.DeepEqual(got, want) {
		t.Fatalf("POST: got %#v, want %#v", got, want)
	}
}
