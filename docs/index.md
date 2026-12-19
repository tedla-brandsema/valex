# Valex overview

Valex checks individual Go values, tagged structs and HTTP submissions.
Start with the type of input you already have.

| Input | First choice | When to use it |
| --- | --- | --- |
| A value | `ValidatorFunc[T]` | Apply an ordinary Go function to one value. |
| A value that must stay valid | `ValidatedValue[T].Set` | Keep the previous value if an update fails. |
| A struct pointer | `ValidateStruct` | Stop at the first processing error. |
| A struct with several editable fields | `ValidateStructAll` | Gather field failures in one pass. |
| An HTTP request | `forms.Validate` or `forms.ValidateAll` | Bind request keys and check the resulting struct. |

## Learn

[Validate three users](quick-start.md), then [compare form validation modes](cookbook.md#report-form-errors).
The examples use the same minimum length rule. The form adds a step that
can fail before a field ever reaches that rule.

## Reference

- [Programmatic validation](programmatic.md) covers guarded assignment and generic validators.
- [Struct tags](struct-tags.md) covers registration, isolated registries, chaining and the [directive catalog](struct-tags.md#the-catalog).
- [Forms](forms.md) defines binding, status mapping and field precedence.
- [Errors](errors.md) explains how to inspect a cause and locate its field.
- [Go API](https://pkg.go.dev/github.com/tedla-brandsema/valex) lists exported signatures.

Reference fragments focus on a single operation. See the [complete programs](../examples/README.md)
for imports and setup.

## Cookbook

[Choose a task](cookbook.md) to isolate rules, normalize input, protect a
stored value, write a custom directive or return form feedback.

## Architecture

[Follow a call across package boundaries](architecture.md) to see how
Valex combines its own registry and form binding with Tagex execution.

## Versions

The [installation command](../README.md#installation) pins v0.3.0. This
checkout includes [additional fixes](../CHANGELOG.md#unreleased). The guides
call out behavior that differs. Tagex v0.5.0 is the dependency in [go.mod](../go.mod).
