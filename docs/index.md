# Valex overview

Struct tags are optional. A struct is a Go value, so you can pass it
directly to a validator just as you would an integer or a string.
Choose where to express your rules.

| I want to… | Use |
| --- | --- |
| Check a value or a whole record in Go | [Validator or ValidatorFunc](programmatic.md) |
| Keep the previous value when an update fails | [ValidatedValue.Set](programmatic.md#validatedvalue) |
| Declare rules on fields and stop at the first error | [ValidateStruct](struct-tags.md) |
| Collect field failures from tags | [ValidateStructAll](errors.md#collecting-every-field-error) |
| Bind HTTP input before running my own checks | [forms.Bind](forms.md) |
| Bind HTTP input and run tag rules | [forms.Validate or forms.ValidateAll](forms.md) |

## Learn

Check three users [with plain Go](quick-start.md#programmatic-validation)
or [with struct tags](quick-start.md#tag-based-validation). Compare where the
age bounds are defined and who adds the field name to an error.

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

[Explore the package structure](architecture.md), the two validation paths and the boundary between HTTP binding and validation.

## Versions

The [installation command](../README.md#installation) pins v0.3.0. This
checkout includes [additional fixes](../CHANGELOG.md#unreleased). The guides
call out behavior that differs. Tagex v0.5.0 is the dependency in [go.mod](../go.mod).
