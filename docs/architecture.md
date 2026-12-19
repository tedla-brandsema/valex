# Valex architecture

Valex separates the rules that decide whether a value is valid from the
mechanism that selects which rules to run. In Go code, the caller chooses
a validator and passes it a value. With optional struct tags, the caller
chooses a registry and Tagex finds the rules declared on each field.

The root package supports both approaches. Two independent packages supply
ready-made rules and HTTP form handling. An application can use either,
both, or just the root package with its own rules.

## Package structure

![The validators and forms packages each import valex and Tagex. The root package imports Tagex.](assets/dependencies.svg)

- **`valex`** defines the [value validation interface](../validator.go),
  manages [registries for tagged fields](../tag.go) and exposes
  [field errors](../errors.go). It imports neither the catalog nor `net/http`.
- **`valex/validators`** implements [reusable rules](../validators/validators.go).
  The application chooses which ones to call or register. Importing the
  package leaves the registry unchanged.
- **`valex/forms`** [binds request data](../forms/form.go) to Go fields and
  maps errors to HTTP status codes. It can use any registered directive,
  including one supplied by the application.
- **Tagex** is the external [module dependency](../go.mod) that provides
  the directive interface, field traversal, parameter binding and hooks.
  The form binder also uses its parameter parser for `field` tags.

The arrows show imports. A direct validation call can run entirely in Go
code you supply, even though the root package imports Tagex for tag support.

## How rules run

### Programmatic validation

A `Validator[T]` has one method, `Validate(T) error`. The caller supplies
the value and receives the rule's error, with `nil` indicating success.
Because `T` can be a whole struct, a rule can compare fields without
modifying the type or registering anything.

`ValidatorFunc[T]` adapts a function to that interface. `ValidatedValue[T]`
uses the same interface to guard assignment. Its `Set` method calls the
validator before writing, so a failed update preserves the previous value.
The application controls when checks run and how to combine their errors.

### Tag-based validation

A `Registry` owns a Tagex tag named `val`. Registration associates a
directive name with an implementation in that registry. Package-level
functions share a default registry. Private registries let callers give
the same name different meanings without affecting each other.

`ValidateStruct` and `ValidateStructAll` delegate to `tagex.ProcessStruct`
and `tagex.ProcessStructAll` respectively. Tagex walks the fields, resolves
directive names, binds parameters and calls `Handle`. Valex exposes the
resulting error types and provides `FieldErrors` to index failures by path.

A tag directive implements `tagex.Directive[T]`. That contract is independent
of `Validator[T]`. The built-in directives implement both, so they can share
the same checks between the two paths. The [generic validators](programmatic.md#ready-made-validators)
only need the direct interface.

## One age rule, two entry points

The [two signup programs](quick-start.md) apply the same inclusive range
to a user's age. Follow the arrows to see where the two calls meet.

![Go code calls Validate directly. Tagex calls the registered directive’s Handle method, which delegates to the same Validate method.](assets/packages.svg)

In the untagged program, the caller sets `Min` and `Max`, passes the age to
`Validate` and adds the field name to any error. In the tagged program,
Tagex reads the bounds from `val:"rangeint,min=0,max=120"`. The
[range directive](../validators/validators.go) calls `Validate` from
`Handle` and returns the original integer alongside the result. Both reject
200. The tagged path also identifies the field and directive automatically.

## Which rules run?

For tagged structs, extra tags passed to the registry run before `val` on
each field. Within a tag, directives run from left to right. A failure
ends that field's chain. First-error mode stops the walk, while accumulated
mode continues with other fields. Earlier mutations remain in either mode.

![Trimming a padded two-letter name before the length rule rejects it. A failed chain stops there. Accumulated validation continues to the next field.](assets/execution.svg)

The catalog supplies checks. A custom mutation can first change the input.
For example, trimming `"  ab  "` before checking a minimum of three leaves
two bytes and fails. Checking the raw input first passes, even though
the subsequent trim leaves the same two bytes. Decide which value
your policy applies to. See [chain semantics](struct-tags.md#chaining-directives).

## Two phases of a form

**Binding** converts text into Go values using `field` tags. `forms.Bind`
stops there, leaving the choice of validator to the caller. The combined
helpers then run **validation** through the selected `val` registry.
When the request parses and the destination is valid, the choice of
mode determines whether a binding failure stops the call.

| Event | ValidateWith | ValidateAllWith |
| --- | --- | --- |
| A field cannot bind | Return a binding error immediately | Keep the error and validate the partially bound struct |
| One directive fails | Stop processing at that error | Stop that chain and continue checking other fields |
| All directives pass | Success hook can run | Success hook can run even with a pending binding error |

Consider a form with an integer age and a minimum length rule on the name
only. Submit `age=abc&name=Ada`. In accumulated mode the age conversion fails,
but the name passes. The struct's `Success` hook runs and the form call
still returns 422. Save only after the outer call returns nil. This case is
covered by [TestFormHookBoundary](../forms/lifecycle_boundary_test.go).

The [signup recipe](cookbook.md#report-form-errors) adds a rule on age itself.
It shows how one field can fail in both phases and still yield a single useful
message. The [forms reference](forms.md#every-error-at-once) defines precedence.

For the detailed hook sequence see [Tagex's execution diagram](https://github.com/tedla-brandsema/tagex/blob/b07064afb80cdc6054e78032e25aae98c6e620b8/docs/architecture.md#execution-order).
