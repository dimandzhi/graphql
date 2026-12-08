# github.com/dimandzhi/graphql

A fork of [github.com/graphql-go/graphql](https://github.com/graphql-go/graphql) that supports `null` input values:
the `null` literal and `null` given in variables, which upstream drops or doesn't parse. Everything else is
upstream's. The fork follows upstream releases (tags) only.

## Versions

A release tag is the upstream version plus the fork's own version (`.version`), component by component: upstream
v0.8.1 + `.version` 0.1.0 = v0.9.1. The upstream version is the latest upstream tag merged into the release.
`scripts/release.sh` computes and checks the tag. The fork's v0.7.x and v0.8.1–v0.8.4 predate this scheme.

## `null`

Target: the [GraphQL specification, September 2026](https://spec.graphql.org/September2026/) (the latest edition),
for input values only: Null Value, Input Objects, List and Non-Null input coercion (3.10–3.12), Values of Correct
Type (5.6.1), Input Object Required Fields (5.6.4), Coercing Variable Values (6.1.2) and Coercing Field Arguments
(6.4.1). The fork was checked against these sections (see below for the differences). The rest of the library is
upstream's and isn't checked against any edition: upstream names none, it follows an older graphql-js, and its
validation rules predate the June 2018 edition.

What a resolver gets in `p.Args`, the same for a literal in the query text and for variables:

| Given                                      | `p.Args`                                                     |
|--------------------------------------------|--------------------------------------------------------------|
| a value                                    | the value                                                    |
| `null`                                     | `nil`, the key present: `v, ok := p.Args["a"]`, `ok`, `v == nil` |
| nothing                                    | the default value, or no key                                 |
| a variable not given (no default)          | as nothing: the argument's or field's default, or no key     |
| `null` in a list, `[1, null]`              | `[]any{1, nil}`                                              |

Input object fields follow the same rules, at any depth: a field given `null` is `nil` with its key, a field not
given has its default, or no key. `ResolveInfo.VariableValues` likewise: a variable given `null` is `nil` with its
key, one not given has no key.

A non-null type never gets `null`: a `null` literal or a `null` variable for a non-null argument, input field or list
item is a validation error, or an execution error ("must not be null") when a nullable variable with a default is
used for it.

Example: [examples/crud-null](examples/crud-null).

## Differences from the specification

Kept on purpose, stricter than the spec (upstream's rules, from editions before June 2018): a non-null input must be
given explicitly.

- A non-null argument or input field with a default value can't be left out: "is required but not provided". The
  spec applies the default.
- A nullable variable can't be used for a non-null argument or input field that has a default value. The spec allows
  it.
- A non-null variable can't have a default value ("is required and will not use the default value"). The spec
  allows it.

Not supported, as upstream: OneOf input objects (`@oneOf`, 3.10.1).

Error messages keep graphql-js's wording, e.g. a variable given `null` for a non-null type "was not provided"; the
spec doesn't fix wording.

## Other changes

- Introspection: a default value given as `*ast.StringValue` is shown as its text, as is (e.g. a database default
  expression); other default values are printed as GraphQL literals.
- Go 1.25, modernized code (`go fix`), staticcheck clean (`staticcheck.conf`).
- A panic with a value that isn't an error, in an extension hook or a subscription, is an error in the result; it
  crashed the process.

## Changes

### v0.9.1 (upstream v0.8.1 + 0.1.0)

Behaviour changes:

- `null` reaches resolvers as `nil` with its key present, for every type. From the query text it was
  `*ast.NullValue`; from variables it was dropped, or replaced by the default; an enum's was `*sql.NullString`.
- An enum not given gets its default (was `*sql.NullString`).
- `ResolveInfo.VariableValues`: a variable not given has no key (was `nil`), one given `null` is `nil`.
- A variable's default applies only when the variable isn't given; given `null`, it's `null`.
- A `null` for a non-null type is an error (a `null` literal reached the resolver).
- `graphql.NullValue` is removed: nothing gave it.
- The printer prints `null` (was `<nil>`).
- Go 1.25.
