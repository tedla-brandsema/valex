# Valex architecture

The programmatic API is the foundation of Valex. You can use it alone,
then opt into ready-made validators, struct tags or HTTP form handling
where each helps.

## Introduction

A rule that compares the start and end of a booking needs both times.
It doesn't need to know whether the change came from a web form, a file
or another Go function. Keeping the rule independent of its input source
lets every caller enforce the same policy.

Valex expresses that separation through a small interface. Your code
provides a rule, and the caller decides when to check a value and what
to do if the check fails.

## How rules run

### Programmatic validation

The [core interface](../validator.go) has one method, `Validate(T) error`.
You choose `T`. It can be a single value or a complete record.
`ValidatorFunc[T]` adapts an ordinary Go function to this interface.
Call `Validate` to check a value without storing it, or pass the same
rule to `ValidatedValue[T]` to guard updates.

Follow a proposed change through the [booking example](cookbook.md#keep-the-last-valid-value).

1. The caller passes a booking from 09:00 to 11:00 to `Set`. The rule
   returns `nil`, so Valex stores the booking.
2. The caller proposes 14:00 to 13:00. `Set` passes the complete proposal
   to the same rule. The rule returns an error because the end precedes
   the start.
3. `Set` returns the error before assignment. `Get` still returns the
   original 09:00 to 11:00 booking.

That is the entire call path. The rule runs without field traversal,
registration or request parsing.

### Ready-made validators

The optional [validators package](../validators/validators.go) supplies
implementations of the same interface. You can replace a hand-written
integer check with `IntRangeValidator`, pass it to `ValidatedValue[int]`
or [combine it with another rule](cookbook.md#combine-checks-in-go).
All three are direct Go calls. Importing the package registers nothing.

### Tag-based validation

Opt into tag processing when you want Valex to find rules on fields
for you. Call `ValidateStruct` or `ValidateStructAll` explicitly.
Passing the same record to a `ValidatorFunc` simply calls your function.

A `Registry` owns a Tagex tag named `val`. Registration associates a
directive name with an implementation in that registry. Package-level
functions share a default registry. Private registries let callers give
the same name different meanings without affecting each other.

`ValidateStruct` and `ValidateStructAll` delegate to `tagex.ProcessStruct`
and `tagex.ProcessStructAll` respectively. Tagex walks the fields, resolves
directive names, binds parameters and calls `Handle`. Valex exposes the
resulting error types and provides `FieldErrors` to index failures by path.

A tag directive implements `tagex.Directive[T]`. You can
[write one without the catalog](cookbook.md#add-a-rule-for-pairs-of-seats).
Catalog directives implement both `tagex.Directive[T]` and
`valex.Validator[T]`, so you can reuse a check across the two paths.
The [generic validators](programmatic.md#ready-made-validators) only
implement the direct interface.

### HTTP forms

The optional [forms package](../forms/form.go) can stop after converting
text to Go values. Use `forms.Bind` with `field` tags, then pass the
result to your existing Go function. Choose `forms.Validate` or
`forms.ValidateAll` when you also want the [tag validation pass](#two-phases-of-a-form).

## Package structure

![The optional validators and forms packages import valex and Tagex independently. The root valex package contains the core API and optional tag support.](assets/dependencies.svg)

The arrows show Go imports. The root package imports neither
`valex/validators` nor `valex/forms`. You decide whether to import
either of them. They also work independently of one another.

The [registry implementation](../tag.go) lives in the root package
alongside the [core API](../validator.go). That explains why Go fetches
[Tagex](../go.mod) even for a program that never reads a tag.
Your own program needs no Tagex import to call `Validate` or `Set`.

## One age rule, two entry points

Suppose a signup record has an age of 200 and your program accepts ages
from 0 through 120. Both [signup programs](validating-records.md) opt
into the catalog. Only one also uses tags. Follow the arrows to see
where the calls meet.

![Go code calls Validate directly. Tagex calls the registered directive’s Handle method, which delegates to the same Validate method.](assets/packages.svg)

In the untagged program, the caller sets `Min` and `Max`, passes the age to
`Validate` and adds the field name to any error. In the tagged program,
Tagex reads the bounds from `val:"rangeint,min=0,max=120"`. The
[range directive](../validators/validators.go) calls `Validate` from
`Handle` and returns the original integer alongside the result. Both reject
200. The tagged path also identifies the field and directive automatically.

## Which rules run?

A registry holds the available directives. The caller owns the record.
When a directive writes a new value, the next check sees that change
directly on the record. Valex keeps no backup.

For tagged structs, extra tags passed to the registry run before `val` on
each field. Within a tag, directives run from left to right. A failure
ends that field's chain. First-error mode stops the walk, while accumulated
mode continues with other fields. Earlier mutations remain in either mode.

![Trimming a padded two-letter name before the length rule rejects it. A failed chain stops there. Accumulated validation continues to the next field.](assets/execution.svg)

A custom directive can change the input before a catalog rule sees it.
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
