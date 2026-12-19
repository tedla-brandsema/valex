# Architecture · Where validation happens

An application can check a Go value without importing an HTTP binder. It
can also bind a request and validate the resulting struct with the same
rules used by a batch importer. The separation rests on who owns each step.

![The application selects optional forms and validators. Valex owns the registry. Tagex walks fields and dispatches the registered directives.](assets/packages.svg)

| Component | Responsibility |
| --- | --- |
| Application | Select rules, choose a registry and decide when to persist a result. |
| `valex` | Guard values, expose the `val` registry, select first or accumulated processing and index field errors. |
| `valex/validators` | Supply ready-made checks. The application explicitly registers tag directives. |
| `valex/forms` | Parse request values, bind `field` tags and combine binding and validation errors. |
| Tagex | Apply parameters, traverse struct fields, dispatch directives and invoke hooks. |

A plain `ValidatedValue.Set` calls its validator directly. The tag machinery
enters the picture when you validate a struct. The module pins Tagex v0.5.0.
Its [directive](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/directives.md)
and [parameter](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/parameters.md)
references define the shared behavior.

## Which rules run?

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
