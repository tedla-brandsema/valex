# HTTP forms

`valex/forms` binds `net/http` request values into a struct, then validates the
struct's `val` tags. It is a separate package so the core engine never imports
`net/http` — programs that only validate in code or by tag don't pull it in.

To bind request values without running validation directives, use `forms.Bind` and
pass the populated struct to [your own validator](programmatic.md). The `field` tag
controls binding independently of the optional `val` rules.

The combined helpers use two tags.

- `field` maps a struct field to a request key and controls binding.
- `val` (the engine's tag) validates the bound value.

```go
type Signup struct {
	Name  string `field:"name"  val:"min,size=3"`
	Email string `field:"email" val:"email"`
}
```

## Validate

`forms.Validate` parses the request, binds it, validates it, and returns `nil` or
a `*forms.Error` carrying an HTTP status code:

```go
func handler(w http.ResponseWriter, r *http.Request) {
	var in Signup
	if err := forms.Validate(r, &in); err != nil {
		http.Error(w, "Invalid form", forms.Status(err))
		return
	}
	// ... use in
}
```

Binding reads from `request.ParseForm`, which merges the POST body **and** the
URL query string, so GET requests with query parameters work too. The directives
referenced by your `val` tags must be registered first (see
[struct-tags.md](struct-tags.md#registering-directives)).

To validate against an isolated [registry](struct-tags.md#registries) instead of
the global default — for test isolation, or two differently-configured form
validators in one process — use `ValidateWith` (or `NewWith` for the reusable
`Validator`); both still return a `*forms.Error` with its status code:

```go
err := forms.ValidateWith(r, &in, reg) // reg is a *valex.Registry
```

## The field tag

The first token is the request key; the rest are `key=value` options:

| Option | Default | Description |
| --- | --- | --- |
| *(key)* | field name | request key to read |
| `max` | `1` | maximum number of submitted values for this key |
| `required` | `false` | report `ErrFieldRequired` when the value is missing or empty |
| `default` | — | value to bind when the field is missing or empty |

The examples below describe the current checkout. Empty positional keys
and status handling for invalid configuration were corrected after v0.3.0.
See [Unreleased](../CHANGELOG.md#unreleased).

Leave the positional key empty to use the Go field name: `field:""` binds from
that field's name, while `field:",max=2"` uses the field name and applies the
option.

```go
type Search struct {
	Q      string   `field:"q,required=true"`
	Tags   []string `field:"tag,max=5"`
	Page   int      `field:"page,default=1"`
}
```

## Binding without an HTTP handler

`forms.Bind` binds a `url.Values` into a struct using `field` tags only — no
parsing, no validation — for use outside a request:

```go
err := forms.Bind(&in, url.Values{"name": {"Gopher"}})
```

`forms.New(r)` returns a `*Validator` you can call `Validate` on repeatedly if
you want to separate parsing from validation.

## Errors

`Validate` and `ValidateAll` wrap every failure in `*forms.Error`:

| Method | Returns |
| --- | --- |
| `Error()` | the wrapped message |
| `Unwrap()` | the underlying error (for `errors.As` / `errors.Is`) |
| `StatusCode()` | the HTTP status |

`forms.Status(err)` maps errors to a status: **422** for field-level problems —
a validation failure (`*valex.TagError`) or a binding failure caused by submitted
input (a value that can't convert to the field type, too many values, a missing
required field) — and **400** for a request that couldn't be parsed or invalid
`field` tag configuration (syntax, parameters, `max`, or `default`). A
configuration error takes precedence when `ValidateAll` joins it with
field-level failures; otherwise a field-level error remains 422 when a neighbor
also fails. Because the wrapped errors are the types [valex re-exports](errors.md),
inspect them with `errors.As` without importing `tagex`.

### Every error at once

`Validate` stops at the first failure. To report everything wrong with a
submission, use `ValidateAll` (or `ValidateAllWith`) with `FieldErrors`:

```go
if err := forms.ValidateAll(r, &in); err != nil {
	for field, fe := range forms.FieldErrors(err) {
		fmt.Printf("%s: %v\n", field, fe)
	}
}
```

`FieldErrors` merges binding *and* validation failures into a map keyed by struct
field path (`Name`, `Address.Zip` — not the request key; translate when
rendering). When a field fails both — e.g. `age=abc` on an `int` with a range
rule — the binding error wins, since "not a number" is the actionable message.
Request-level and configuration errors are omitted, so keep `err` itself
authoritative and render the map on top.

## Lifecycle hooks

The [Tagex hooks](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/hooks.md)
surround the validation pass. Request parsing and binding happen earlier.
A failed `Before` returns immediately. Field processing errors reach
`Failure`. A successful pass can invoke `Success`.

**Only save a submission after the form call returns nil.** `Validate`
stops at a binding failure. `ValidateAll` can still validate a partially
bound struct and call `Success` while a binding error remains. The form
then returns an error. The same distinction applies to the registry variants.

See [the two phases](architecture.md#two-phases-of-a-form) and the
[executable lifecycle example](../forms/example_hooks_test.go). That example
uses the first-error path. Its persistence hook assumes binding succeeded.
