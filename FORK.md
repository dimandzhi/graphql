# github.com/dimandzhi/graphql

A fork of [github.com/graphql-go/graphql](https://github.com/graphql-go/graphql) that supports `null` input values:
the `null` literal and `null` given in variables, which upstream drops or doesn't parse, with the June 2018 spec's
rules for input values (a non-null argument or input field with a default is optional, upstream follows October
2016), and fixes of some upstream bugs (see the changelog). Everything else is upstream's. The fork follows upstream
releases (tags) only.

## Versions

A release tag is the upstream version plus the fork's own version (`.version`), component by component: upstream
v0.8.1 + `.version` 0.1.0 = v0.9.1. The upstream version is the latest upstream tag merged into the release.
`scripts/release.sh` computes and checks the tag. The fork's v0.7.x and v0.8.1–v0.8.4 predate this scheme.

## `null`

Target: the [GraphQL specification, June 2018](https://spec.graphql.org/June2018/), for input values: Null Value,
Input Objects (3.10), List and Non-Null input coercion, Required Arguments (5.4.2.1), Input Object Required Fields,
All Variable Usages Are Allowed (5.8.5), Coercing Variable Values (6.1.2) and Coercing Field Arguments (6.4.1). The
fork follows it there with no differences; these rules are unchanged up to September 2026, which only adds OneOf input
objects (not supported). Upstream follows the October 2016 edition there (see
[Specification editions](#specification-editions)). The rest of the library is upstream's and isn't checked against
any edition: upstream names none, it follows an older graphql-js.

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

A non-null argument or input object field with a default is optional: not given, it gets its default ("optional,
but never null"). A non-null type never gets `null`: a `null` literal or a `null` variable for a non-null argument,
input field or list item is a validation error, or an execution error ("must not be null") when a nullable variable
is used for it. A nullable variable may be used for a non-null type only if the variable has a default that isn't
`null`, or the argument or input field has a default; not given, it gets that default.

Example: [examples/crud-null](examples/crud-null).

## Specification editions

The input-value rules that changed after October 2016 (in June 2018, unchanged up to
[September 2026](https://spec.graphql.org/September2026/); OneOf input objects came later). Upstream follows
October 2016; the fork follows June 2018:

| Rule                                                              | October 2016 (upstream)             | June 2018 – September 2026            | Fork             |
|-------------------------------------------------------------------|-------------------------------------|---------------------------------------|------------------|
| An input object field with a default, not given                   | left out (3.1.6)                    | the default (Input Objects)           | the default      |
| A non-null argument with a default, not given                     | error (5.3.3.2)                     | the default (Required Arguments)      | the default      |
| A non-null input field with a default, not given                  | error (3.1.6, 3.1.8)                | the default (Input Object Required Fields) | the default |
| A non-null variable with a default                                | invalid (5.7.2)                     | allowed (Coercing Variable Values)    | allowed          |
| A nullable variable for a non-null argument or field with a default | invalid (5.7.6)                   | allowed (All Variable Usages Are Allowed) | allowed      |
| A nullable variable with a default `null` for a non-null type without a default | allowed (5.7.6: any default) | invalid (All Variable Usages Are Allowed) | invalid |
| A nullable variable with a default, given `null`, for a non-null type | error (3.1.8); 6.4.1 passes it on | error (Coercing Field Arguments)    | error            |
| OneOf input objects (`@oneOf`)                                    | —                                   | in September 2026 (3.10.1)            | not supported    |

Upstream applies an input object field's default to literals (the first row), not to variables; the fork to both.
The 6.4.1 row: October 2016's algorithm contradicts its own Non-Null rule (3.1.8); the fork follows 3.1.8, as June 2018
does. OneOf input objects came after June 2018: not supported, as upstream.

Error messages keep graphql-js's wording, e.g. a variable given `null` for a non-null type "was not provided"; the
spec doesn't fix wording.

## Merging upstream

The fork merges upstream's release tags only, never `upstream/master` between releases: the upstream part of a
release's version is always an upstream tag. The fork keeps its history of merges.

Setup, once per clone (upstream's tags apart from the fork's, so `git push --tags` doesn't publish them):

```sh
git remote add upstream https://github.com/graphql-go/graphql.git
git config remote.upstream.fetch '+refs/heads/*:refs/remotes/upstream/*'
git config --add remote.upstream.fetch '+refs/tags/*:refs/upstream-tags/*'
git config remote.upstream.tagOpt --no-tags
git fetch upstream
```

When upstream tags a release:

1. On a branch: `git merge upstream-tags/<tag>`.
2. A conflicted file: take upstream's version, change its imports to `github.com/dimandzhi/graphql`, run
   `go fix -omitzero=false ./...` (the fork's modernization, commit `a5fe431`, is only this tool's output), then
   reapply the fork's own changes (`git diff upstream-tags/<previous tag> master -- <file>` shows them).
3. New upstream files: change their imports too (`github.com/graphql-go/graphql` → `github.com/dimandzhi/graphql`).
4. Keep:
   - `.circleci` deleted (`git rm -r .circleci`);
   - `astFromValue` and its callers giving it the input's type (introspection.go), see the changelog;
   - `null` handling: values.go, rules.go (`isValidLiteralValue`), located.go, the parser, printer and AST;
   - the June 2018 rules (see [Specification editions](#specification-editions)): rules.go
     `ProvidedNonNullArgumentsRule` (an argument with a default isn't required; upstream's open PR #739 does the same),
     `DefaultValuesOfCorrectTypeRule` (a non-null variable may have a default), `VariablesInAllowedPositionRule`
     (`allowedVariableUsage`), `isValidLiteralValue` and values.go `isValidInputValue` (an input field with a default
     isn't required); type_info.go's default value stack (`TypeInfo.DefaultValue`) and validator.go
     `VariableUsage.DefaultValue`;
   - type_info.go `Enter`: an inline fragment without a type condition has the named type (`GetNamed(ti.Type())`).
5. Upstream tests that expect what the fork changed: change them, or remove them:
   - `null` rejected (as of upstream's master in 2026: `TestParse_NullValue`, `TestParse_ValueNullInput`,
     `TestParser_DoesNotAllowNullAsValue`): expect `null`;
   - `TestValidate_VariableDefaultValuesOfCorrectType_NoRequiredVariablesWithDefaultValues`: the fork's
     `..._RequiredVariablesWithDefaultValues` expects the document to be valid.
6. Upstream's planned execution (`Plan`, `ExecutePlan`, `PlanCache`, on its master in 2026, not released yet):
   - resolvers get the same arguments as with `Do`: `ResolveInfo.VariableValues` is the converted copy
     (`resolverVariableValues`), arguments come from `getArgumentValues`;
   - `PlanCache`'s fingerprint (`writeValue`) needs a case for `*ast.NullValue`;
   - test `null` through `PlanCache` with `Normalize`: it turns literals into variables (before the fork's fixes, a
     `null` literal reached the resolver as the string `"&{NullValue ...}"`).
7. `go test ./...`, `go vet ./...`, `staticcheck ./...`; test the fork's users with the merged fork.
8. Merge into master, then `scripts/release.sh --tag` and push the tag. Raise `.version` if the merge needed changes
   of the fork's own (semver: a behaviour change is minor).

Never move or delete a published tag, even for a change of documentation only: the Go module proxy and checksum
database keep a version's first content (its hash covers every file), so a moved tag fails with "checksum mismatch"
for anyone fetching it directly. Release a new version instead.

## Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). "Upstream bug" marks a fix of a bug that
upstream graphql-go has too (on its master, December 2026). **Breaking** marks a change that can need changes in
users' code.

### v0.10.2 — 2026-12-15

Upstream v0.8.1 + fork 0.2.1.

#### Fixed

- Upstream bug: an inline fragment without a type condition (`... { name }`, `... @include(if: $x) { name }`) in a list
  or non-null field was a validation error: "Fragment cannot be spread here as objects of type "Pet" can never be of
  type "[Pet]"". It took the field's type with its list and non-null wrappers; now without them, as graphql-js.

### v0.10.1 — 2026-12-14

Upstream v0.8.1 + fork 0.2.0.

#### Changed

- Required arguments, input fields and variables follow the June 2018 edition (see
  [Specification editions](#specification-editions)); upstream follows October 2016:
  - a non-null argument (of a field or a directive) or input object field with a default is optional: not given, it
    gets its default (was "is required but not provided" / "Expected "Int!", found null.");
  - a non-null variable may have a default (was "is required and will not use the default value"): not given, it
    gets its default;
  - a nullable variable may be used for a non-null argument or input field that has a default (was "used in position
    expecting type"): not given, it gets the default; given `null`, an execution error ("must not be null").

  Documents valid before stay valid, but one:
- **Breaking:** a nullable variable whose default is `null` (`$v: Int = null`), used for a non-null argument or input
  field without a default: a validation error, "used in position expecting type" (was valid, and failed at execution
  unless the variable was given).
- `FORK.md` targets the June 2018 edition for input values (was October 2016).

#### Added

- `TypeInfo.DefaultValue()`: the default value of the argument or input object field being visited;
  `VariableUsage.DefaultValue`: the default value where a variable is used.

### v0.9.2 — 2026-12-08

Upstream v0.8.1 + fork 0.1.1.

#### Removed

- The dependency on `github.com/dimandzhi/handler`: only `examples/crud-null` used it (and it required the fork's
  v0.8.1 back). The fork has no dependencies, as upstream; the example serves GraphQL with `net/http`.

#### Added

- `FORK.md`: the changelog, how to merge upstream.

### v0.9.1 — 2026-12-08

Upstream v0.8.1 + fork 0.1.0.

#### Changed

- **Breaking:** `null` reaches resolvers as `nil` with its key present, for every type, given in the query text or in
  variables (see [`null`](#null)). From the query text it was `*ast.NullValue`; from variables it was dropped, or
  replaced by the default; an enum's was `*sql.NullString`.
- An enum not given gets its default (was `*sql.NullString`).
- A variable's default applies only when the variable isn't given; a variable given `null` is `null`.
- `ResolveInfo.VariableValues`: a variable given `null` is `nil`, one not given has no key (was `nil` for both).
- **Breaking:** introspection: a default given as `*ast.StringValue` is no longer shown as its text (v0.8.4's
  workaround for list defaults, see Fixed): it's a Go value like any other and gives no sensible literal. Give list
  defaults as lists (`[]any{1, 2}`).
- Go 1.25 (`go.mod`). The code is modernized (`go fix`) and staticcheck clean (`staticcheck.conf`).

#### Added

- `*ast.NullValue` encodes as JSON `null`.
- Versioning: `.version` and `scripts/release.sh` (see [Versions](#versions)); this file.

#### Removed

- **Breaking:** `graphql.NullValue`: nothing gave it since v0.7.9 (the built-in scalars' branches returning it were
  unreachable).
- The CircleCI configuration (upstream's; the fork has no CI).

#### Fixed

- Upstream bug: introspection's `defaultValue` passed the argument, not its type, to `astFromValue` (since 2015): a
  list default was Go text in a string (`"[1 2 3]"`), an enum default its internal value, an input object default Go
  text. Now a GraphQL literal of the type, as graphql-js's `astFromValue`: lists, input objects (`{a: 1}`), enum
  values by name, scalars by their `Serialize` (custom ones too), `null` list items and fields.
- Upstream bug: a panic with a value that isn't an error (`panic("boom")`) in an extension hook, or in execution
  outside field resolution, crashed the process; in a subscription it was dropped silently. Now an error in the
  result.
- Upstream bug: a field error raised as an already located error had no path. Now it gets the field's path and keeps
  its locations, as graphql-js's `locatedError`.
- A `null` literal for a non-null argument, input field or list item passed validation and reached the resolver; now
  a validation error. A nullable variable with a default, given `null` for a non-null type, is an execution error.
- The printer printed `null` as `<nil>`.
- `examples/crud-null` checked for `graphql.NullValue`, which nothing gave: its `null` handling never worked.

### Before v0.9.1

Tagged with the upstream version they were based on, without `.version`.

- **v0.8.4** — 2025-06-04: introspection shows a default given as `*ast.StringValue` as its text (a workaround for
  list defaults, replaced in v0.9.1).
- **v0.8.1, v0.8.2, v0.8.3** — 2025-02-18, upstream v0.8.1: an enum not given in an input object from variables is
  left out of the arguments (was `*sql.NullString`).
- **v0.7.9, v0.7.9.2, v0.7.9.3** — 2020-10, upstream v0.7.8: a `null` literal reaches resolvers as `*ast.NullValue`,
  for every type (the built-in scalars gave `graphql.NullValue{}`, enums nothing); an enum given `null` in variables
  as `*sql.NullString`.
- **v0.7.8** — 2019-06-20, upstream v0.7.8: the `null` literal (parser, `ast.NullValue`, the built-in scalars give
  `graphql.NullValue{}`, `examples/crud-null`); import paths `github.com/dimandzhi/graphql`.
