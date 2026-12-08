# github.com/dimandzhi/graphql

A fork of [github.com/graphql-go/graphql](https://github.com/graphql-go/graphql) that supports `null` input values:
the `null` literal and `null` given in variables, which upstream drops or doesn't parse. Everything else is
upstream's. The fork follows upstream releases (tags) only.

## Versions

A release tag is the upstream version plus the fork's own version (`.version`), component by component: upstream
v0.8.1 + `.version` 0.1.0 = v0.9.1. The upstream version is the latest upstream tag merged into the release.
`scripts/release.sh` computes and checks the tag. The fork's v0.7.x and v0.8.1–v0.8.4 predate this scheme.

## `null`

Target: the [GraphQL specification, October 2016](https://spec.graphql.org/October2016/), the first edition with
`null`, for input values: Null Value (2.9.5), Input Objects, Lists and Non-Null input coercion (3.1.6–3.1.8), the
validation of arguments and variables (5.3.3.2, 5.7.2, 5.7.6), Coercing Variable Values (6.1.2) and Coercing Field
Arguments (6.4.1). Upstream's validation rules are this edition's; the fork's `null` handling follows it, with one
rule of later editions (see [Specification editions](#specification-editions)). The rest of the library is
upstream's and isn't checked against any edition: upstream names none, it follows an older graphql-js.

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

## Specification editions

The input-value rules that changed after October 2016 (in June 2018, unchanged up to
[September 2026](https://spec.graphql.org/September2026/); OneOf input objects came later), and the fork's:

| Rule                                                              | October 2016                        | June 2018 – September 2026            | Fork             |
|-------------------------------------------------------------------|-------------------------------------|---------------------------------------|------------------|
| An input object field with a default, not given                   | left out (3.1.6)                    | the default (Input Objects)           | **the default**  |
| A non-null argument with a default, not given                     | error (5.3.3.2)                     | the default (Required Arguments)      | error            |
| A non-null input field with a default, not given                  | error (3.1.6, 3.1.8)                | the default (Input Object Required Fields) | error       |
| A non-null variable with a default                                | invalid (5.7.2)                     | allowed (Coercing Variable Values)    | invalid          |
| A nullable variable for a non-null argument or field with a default | invalid (5.7.6)                   | allowed (All Variable Usages Are Allowed) | invalid      |
| A nullable variable with a default, given `null`, for a non-null type | error (3.1.8); 6.4.1 passes it on | error (Coercing Field Arguments)    | error            |
| OneOf input objects (`@oneOf`)                                    | —                                   | in September 2026 (3.10.1)            | not supported    |

The one difference from October 2016: an input object field not given gets its default, as in later editions
(upstream applies it to literals; the fork to variables too). The 6.4.1 row: October 2016's algorithm contradicts its
own Non-Null rule (3.1.8); the fork follows 3.1.8, as June 2018 does.

Error messages keep graphql-js's wording, e.g. a variable given `null` for a non-null type "was not provided"; the
spec doesn't fix wording.

## Other changes

- Introspection: `defaultValue` is the default value as a GraphQL literal, by the argument's or input field's type,
  as graphql-js's `astFromValue`: lists (`[1, 2, 3]`), input objects (`{a: 1}`), enum values by name (`RED` for
  the internal value `"red"`), scalars by their `Serialize` (custom ones too), `null` (a default `*ast.NullValue`,
  list items, fields). Upstream passes the argument instead of its type, so a list default is Go text in a string
  (`"[1 2 3]"`), and enum and input object defaults are wrong.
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
- Introspection `defaultValue` is a GraphQL literal for lists, input objects and enums (see Other changes). A default
  given as `*ast.StringValue` (the fork's v0.8.4: its text shown as it is) isn't special any more: as any Go value,
  it goes through the type's `Serialize`, which gives no sensible literal. Give list defaults as lists
  (`[]any{1, 2}`); resolvers get them as given.
- Go 1.25.
