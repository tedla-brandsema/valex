# HTTP forms

The optional `valex/forms` package converts submitted text to Go values.
You can apply your own Go rule to those values or opt into tag validation.

## Introduction

An age of `abc` and an age of `16` can both fail an adult signup form,
but they call for different feedback. The first can't be read as a
number. The second can, so a minimum age rule can explain why it fails.

If your application already has Go values, you can pass them straight
to a [core validator](programmatic.md). For form text, choose how much
work to give the forms package.

- [Bind values](#binding-without-an-http-handler) with `forms.Bind`.
  The `field` tag tells the binder which key to read. You can then call
  your own rule without a catalog, `val` tags or directive registration.
- [Bind and validate](#validate) with `forms.Validate` or `forms.ValidateAll`.
  These calls also run the `val` directives you registered. You can
  supply your own directives or choose them from the optional catalog.

The following handler uses both tags and the catalog. For a complete
local program, [compare both kinds of error](cookbook.md#report-form-errors)
or [send a form body](cookbook.md#validate-a-post-request).

## Validate

This handler accepts a screen name and an email address. Register the
two rules once at startup. Create a fresh destination for each request
so that a missing value can't retain data from a previous submission.

```go
type Signup struct {
	Name  string `field:"name"  val:"min,size=3"`
	Email string `field:"email" val:"email"`
}

func init() {
	valex.MustRegisterDirective(&validators.MinLengthValidator{})
	valex.MustRegisterDirective(&validators.EmailValidator{})
}

func handler(w http.ResponseWriter, r *http.Request) {
	var in Signup
	if err := forms.Validate(r, &in); err != nil {
		http.Error(w, "Invalid form", forms.Status(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
```

`forms.Validate` calls `r.ParseForm`. It reads `r.Form`, which includes
URL query values and, for a URL-encoded POST, body values too. If the
same key appears in both, the default limit of one value can reject it.
If you want only the parsed body, check the error from `r.ParseForm()`
and pass `r.PostForm` to [Bind](#binding-without-an-http-handler).

Use `forms.ValidateWith(r, &in, reg)` to select a [private registry](struct-tags.md#registries).
To reuse the parsed values, call `forms.New(r)` or `forms.NewWith(r, reg)`
and check the parse error first. The constructors return that error
directly. On success, use the returned validator's `Validate(&in)`
or `ValidateAll(&in)` method.

## The field tag

Give the request key first, followed by comma-separated options.

```go
type Search struct {
	Q    string   `field:"q,required=true"`
	Tags []string `field:"tag,max=5"`
	Page int      `field:"page,default=1"`
}
```

For `q=go&tag=api&tag=web`, binding sets `Q` to `"go"`, `Tags` to
`[]string{"api", "web"}` and `Page` to `1`.

| Option | Default | Effect |
| --- | --- | --- |
| First token | Use an explicit key on v0.3.0 | Select the request key. Untagged fields don't receive values directly. |
| `max` | `1` | Limit the number of submitted values for this key. Use a positive integer. |
| `required` | `false` | Return `forms.ErrFieldRequired` for a missing value. Takes precedence over a default. |
| `default` | None | Convert the supplied fallback when the optional value is missing. Otherwise leave the field unchanged. |

An absent key, an empty list or an empty **first** string counts as
missing. With `tag=&tag=go` the later value won't rescue the first one.
For a present key within the limit, a scalar takes the first value and
a slice receives all values. The binder supports strings, booleans,
integers, floats, pointers and slices. It visits exported fields inside
nested structs and existing non-nil struct pointers.

**Version difference.** On v0.3.0 write `field:"Page"` to read `Page`.
The [checkout](../CHANGELOG.md#unreleased) also accepts `field:""`
and `field:",max=2"` to infer the Go field name.

## Binding without an HTTP handler

When you already have `url.Values`, use `forms.Bind` with a pointer to a
struct. For the `Search` type above, this fragment produces the same
values as the query example.

```go
var in Search
err := forms.Bind(&in, url.Values{"q": {"go"}, "tag": {"api", "web"}})
```

`Bind` stops at the first error and skips validation. Check `err` before
calling [a rule in Go](programmatic.md) or `valex.ValidateStruct(&in)`.
Earlier assignments can survive a binding error.

## Errors

The combined validation calls return `nil` or a `*forms.Error`.
`StatusCode()` gives its HTTP status, `Error()` the message and
`Unwrap()` the cause. `forms.Status(err)` lets you get the status
without a type assertion.

| Outcome | Status |
| --- | --- |
| Success | 200 |
| Failed request parsing | 400 |
| Missing required input, conversion failure or too many submitted values | 422 |
| A `*valex.TagError`, including a missing directive | 422 |

A 422 alone doesn't tell you who can fix the problem. Inspect the
[underlying cause](errors.md#distinguishing-a-rejected-value-from-a-wiring-bug)
before selecting a message.

**Version difference.** On v0.3.0 a nonpositive `max` checked against
submitted input or a default that fails conversion can produce 422.
The checkout treats invalid `field` configuration as 400 and omits the
configuration error from the field map. This status takes priority even
when another field has an input error.

### Every error at once

Use `forms.ValidateAll` or `forms.ValidateAllWith` to collect independent
problems. Pass the returned error directly to `forms.FieldErrors`.
For the signup handler above, replace the `if` block with this fragment
to identify the inputs to highlight on the form.

```go
if err := forms.ValidateAll(r, &in); err != nil {
	fields := forms.FieldErrors(err)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(forms.Status(err))
	fmt.Fprintln(w, "Check your signup details.")
	for _, path := range []string{"Name", "Email"} {
		if fields[path] != nil {
			fmt.Fprintln(w, "Check the", path, "field.")
		}
	}
	return
}
```

The map uses Go field paths such as `Name` or `Address.Zip`. Translate
these to the input names used on your form. If a field fails in both
phases, the binding error wins. The [signup example](cookbook.md#report-form-errors)
shows why. A request can fail without a field path, so always use the
returned error to decide whether to accept the submission.

## Lifecycle hooks

[Tagex hooks](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/hooks.md)
surround validation. A failed `Before` stops the pass. Field processing
errors reach `Failure`. A successful pass can invoke `Success`.

**Save only after the form call returns nil.** `Validate` stops at a
binding failure. `ValidateAll` can run `Success` on a partially bound
struct and still return a binding error. See the [two phases](architecture.md#two-phases-of-a-form)
and the [first-error hook example](../forms/example_hooks_test.go).
