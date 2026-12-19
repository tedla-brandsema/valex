# Architecture · Where validation happens

## One age rule, two entry points

The [two signup programs](quick-start.md) reject an age of 200 using
the same `IntRangeValidator`. The difference is who selects the field,
supplies the bounds and identifies the field in the error.

![Go code calls Validate directly. With tags, a Valex registry delegates to Tagex, which calls Handle. Both paths reach IntRangeValidator.Validate.](assets/packages.svg)

**Programmatic validation.** The application calls `check.Validate(user)`.
[ValidatorFunc.Validate](../validator.go) invokes the function you wrote.
It reads `user.Age` and calls `age.Validate` with the bounds you configured.
The function can validate several fields together, return a domain error
or stop early. There is no tag lookup or registry dispatch on this path.

**Tag-based validation.** The application registers `rangeint` and calls
`ValidateStruct(&user)`. The [registry](../tag.go) passes the struct and
its `val` tag to Tagex. Tagex binds `min` and `max` and calls the directive's
[Handle method](../validators/validators.go). For this rule, `Handle` calls
`Validate` and returns the original integer and the result. A failure carries
the field path and directive name.

A custom `Validator[T]` needs only `Validate(T) error`. A custom tag
directive implements the separate `tagex.Directive[T]` interface. The
built-in directives support both interfaces. The generic
[programmatic validators](programmatic.md#ready-made-validators) work directly.

Tagex v0.5.0 is a [module dependency](../go.mod).
Its [directive](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/directives.md)
and [parameter](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/parameters.md)
references define the shared behavior.

## Which rules run?

The following sections describe the optional tag workflow.

Each Valex registry owns a Tagex tag named `val`. The package functions
use a default registry. A private registry lets two consumers use the same
directive name independently. Optional extra tags run before `val` on
each field. The form binder also calls Tagex to populate its own `field`
options. That step is separate from dispatching validation rules.

![Trimming a padded two-letter name before the length rule rejects it. A failed chain stops there. Accumulated validation continues to the next field.](assets/execution.svg)

The catalog supplies checks. A custom mutation can first change the input.
For example, trimming `"  ab  "` before checking a minimum of three leaves
two bytes and fails. Checking the raw input first passes, even though
the subsequent trim leaves the same two bytes. Decide which value
your policy applies to. See [chain semantics](struct-tags.md#chaining-directives).

## Two phases of a form

**Binding** converts text into Go values. **Validation** checks the resulting
struct. When the request parses and the destination is valid, the choice of
mode determines whether a binding failure stops the call.

| Event | ValidateWith | ValidateAllWith |
| --- | --- | --- |
| Age cannot bind | Return a binding error immediately | Keep the error and validate the partially bound struct |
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
