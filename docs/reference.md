# API reference

Use the core `valex` package to check Go values and guard updates.
The validator catalog, tag integration and HTTP forms are opt-in.

## Which call should I use?

| What you want to do | What you need | Start with |
| --- | --- | --- |
| Check a value or compare fields in a record | Core only | [Validator.Validate](programmatic.md) |
| Keep a working setting when an update fails | Core only | [ValidatedValue.Set](programmatic.md#validatedvalue) |
| Use an existing rule directly in Go | Optional `validators` package | [Ready-made validators](#ready-made-validators) |
| Find rules declared on fields | Optional tag API in `valex` | [ValidateStruct](struct-tags.md) |
| Collect failures across tagged fields | Optional tag API in `valex` | [ValidateStructAll](errors.md#collecting-every-field-error) |
| Convert form strings before calling my own rule | Optional `forms` package | [forms.Bind](forms.md#binding-without-an-http-handler) |
| Parse a request and check tagged fields | Forms and tag integration | [forms.Validate or forms.ValidateAll](forms.md#validate) |

[Install Valex once](quick-start.md#add-valex-to-your-program). The
packages share one module. The [cookbook](cookbook.md) supplies complete
programs. For full type signatures, see the Go documentation for
[valex](https://pkg.go.dev/github.com/tedla-brandsema/valex@v0.3.0),
[validators](https://pkg.go.dev/github.com/tedla-brandsema/valex@v0.3.0/validators)
and [forms](https://pkg.go.dev/github.com/tedla-brandsema/valex@v0.3.0/forms).

## Values and updates

Import `github.com/tedla-brandsema/valex`. `T` is the Go type being
checked. A successful check returns `nil`.
Direct calls require no registration.

| Operation | Contract |
| --- | --- |
| `valex.Validator[T]` | Implement `Validate(T) error` to supply a rule for any Go type. |
| `valex.ValidatorFunc[T]` | Adapt a `func(T) error` to `valex.Validator[T]`. Calling `Validate(value)` returns the function's error unchanged. |
| `v.Set(value)` on `valex.ValidatedValue[T]` | Call `v.Validator.Validate` before assignment. Return `valex.ErrNoValidator` if the validator is missing. A failed check skips assignment. |
| `v.Get()` and `v.String()` | Read the stored value or its `%v` rendering. Before the first successful write the value is the zero value of `T`. |
| `valex.MustValidate(value, rule)` | Return the value on success. Panic with the rule's error on failure. |

## Ready-made validators

Import `github.com/tedla-brandsema/valex/validators` to use the optional
catalog. For example, `age := &validators.IntRangeValidator{Min: 0, Max: 120}`
gives you a `valex.Validator[int]`. Call `age.Validate(200)` to get a
range error without registering a directive.

See [generic rules and composition](programmatic.md#ready-made-validators)
and the [catalog by field type](struct-tags.md#the-catalog). The catalog
lists the Go type and the name to use in tags.

## Register and apply field rules

The tag API lives in `valex`. Use it when you choose to declare
field rules in struct tags. The [custom directive example](cookbook.md#add-a-rule-for-pairs-of-seats)
works without the catalog.

A registry maps directive names to implementations for the `val` tag.
The process default and each new `reg := valex.NewRegistry()` start
empty. Register a pointer implementing `tagex.Directive[T]` for the
field type you intend to check.

| Default registry | Private registry | Result |
| --- | --- | --- |
| `valex.RegisterDirective(d)` | `valex.RegisterDirectiveTo(reg, d)` | Return an error for a blank or duplicate name. |
| `valex.MustRegisterDirective(d)` | `valex.MustRegisterDirectiveTo(reg, d)` | Panic on registration failure. |
| `valex.ValidateStruct(&in)` | `reg.ValidateStruct(&in)` | Return the first failure or `nil`. |
| `valex.ValidateStructAll(&in)` | `reg.ValidateStructAll(&in)` | Return joined failures or `nil`. A failed chain still stops at the failing directive. |

Pass a non-nil pointer to a struct. Both validation calls accept additional
`*tagex.Tag` arguments after it. Those tags run before `val` on each field.
[Earlier writes remain](architecture.md#which-rules-run) if a later rule
fails. Configure a registry once, then use it concurrently with
[independent inputs](struct-tags.md#concurrency).

## HTTP input

Import `github.com/tedla-brandsema/valex/forms` for optional binding.
`Bind` uses `field` tags alone. The combined calls also process `val` tags.

Here `r` is a `*http.Request` and `&in` points to a fresh destination
struct. Binding can modify it even when a call fails.

| Operation | Result |
| --- | --- |
| `forms.Bind(&in, values)` | Bind `url.Values` using `field` tags. Return the first binding error. Skip `val` checks. |
| `forms.Validate(r, &in)` | Parse and bind before running `val`. Stop on the first error. |
| `forms.ValidateAll(r, &in)` | Collect binding and validation failures. Validation can see partially bound values. |
| `forms.ValidateWith(r, &in, reg)` and `forms.ValidateAllWith(r, &in, reg)` | Use the supplied registry. A nil registry selects the default. |
| `forms.New(r)` and `forms.NewWith(r, reg)` | Return the parse error on failure. On success, call `Validate(&in)` or `ValidateAll(&in)` on the returned `*forms.Validator` to reuse the parsed request. |

## Contracts by topic

- [Programmatic validation](programmatic.md) covers shared rules, guarded assignment and the limits of copying.
- [Struct tags](struct-tags.md) covers parameters, chains and custom directives.
- [Errors](errors.md) explains how to inspect causes and use `valex.FieldErrors(err)` for struct paths.
- [HTTP forms](forms.md#errors) defines `forms.Status(err)` and `forms.FieldErrors(err)`, including binding failures.

The examples use v0.3.0. Check the notes on [URL validation](struct-tags.md#the-catalog)
and [form binding](forms.md#the-field-tag) for [changes since that release](../CHANGELOG.md#unreleased).
