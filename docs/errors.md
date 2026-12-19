# Errors

A core validator returns the error your Go code supplies. The optional
tag and form integrations add information about where a failure occurred.

## Introduction

With [programmatic validation](programmatic.md), you decide how to
describe a rejected value. `ValidatorFunc.Validate` returns your
function's error unchanged. `ValidatedValue.Set` passes that error
back and keeps the previous value. If you haven't supplied a validator,
`Set` returns `valex.ErrNoValidator`.

You can handle your own errors with the usual Go tools. If your rule
returns a sentinel error, check it with `errors.Is`. The types below
apply when you opt into field processing.

## Tag and form errors

An email field can fail because the address is malformed or because
the program never registered its email rule. Asking the person to
retype the address only helps in the first case.

For tagged records, `errors.As` can find a specific error type inside
a wrapped failure. Use `errors.Is` for a known sentinel such as
`forms.ErrFieldRequired`. The fragments below assume `err` holds the
result of the validation call.

## Re-exported types

Valex exposes Tagex error types as aliases. For example, a
`*valex.ConversionError` and a `*tagex.ConversionError` represent the same
type. You only need the Valex import to identify it.

| Type | Meaning |
| --- | --- |
| `ProcessError` | Carries the stage, field path, directive, parameter and cause when available |
| `TagError` | Identifies the tag whose processing failed |
| `HandleError` | The directive's `Handle` returned an error |
| `HookError` | A `Before`, `Success` or `Failure` hook returned an error |
| `InvalidTargetError`, `NilTagError`, `MaxDepthError` | Invalid target, nil tag or traversal depth exceeded |
| `EmptyDirectiveNameError`, `DuplicateDirectiveError` | A registration used a blank or previously registered name |
| `UnknownDirectiveError` | This registry has no directive with the requested name |
| `DirectiveParseError`, `ParamParseError` | Missing directive name or malformed parameter |
| `MissingParamError`, `ParamConflictError` | A required parameter is missing or conflicts with a default |
| `ConversionError`, `UnsupportedParamTypeError` | Converting a directive parameter failed or its type is unsupported |
| `TypeMismatchError` | The directive expects a different field type |
| `FieldAccessError`, `FieldSetError` | Reading a field or writing a result failed |

## The shape of a validation failure

`ValidateStruct` wraps a failed `val` directive in a `*TagError` (carrying the
tag key) around a `*ProcessError` (carrying the field path and directive). The [tagged signup program](validating-records.md#tag-based-validation)
produces this failure for an age of 200.

```text
tag "val" error: directive processing field "Age" directive "rangeint": value 200 is out of range [0, 120]
```

You can record the location without copying submitted values into a log.

```go
var pe *valex.ProcessError
if errors.As(err, &pe) {
	log.Printf("field=%s directive=%s", pe.FieldPath, pe.Directive)
}
```

`Stage` reports which phase failed. Valex re-exports the stage constants
`StageInput`, `StagePre`, `StageDirective`, `StageParam`, `StagePost` and `StageStruct`.

## Distinguishing a rejected value from a wiring bug

An unknown directive usually means a missing registration or a typo.
A `HandleError` tells you the directive ran. Its cause may be a rejected
value, a misconfigured rule or a failure inside a custom check.

```go
var unknown *valex.UnknownDirectiveError
var handled *valex.HandleError
switch {
case errors.As(err, &unknown):
	log.Print("check the directive name and registry")
case errors.As(err, &handled):
	log.Print("inspect the rule's cause")
}
```

Use feedback you wrote for known failures. Raw errors can include the
input itself. If a custom rule wraps a sentinel, use `errors.Is` to
recognize it. Try [a missing registration and its repair](cookbook.md#isolate-a-rule-set).

## Collecting every field error

`ValidateStruct` stops at the first failure. `ValidateStructAll` joins
failures across fields. A [chain](struct-tags.md#chaining-directives)
still stops at its first failing directive. Calling `errors.As` once on
a joined error finds only the first matching cause.

For a record like the tagged `User` in the Quickstart, examine paths in
the order you want to display them.

```go
if err := valex.ValidateStructAll(&user); err != nil {
	fields := valex.FieldErrors(err)
	for _, path := range []string{"Name", "Email", "Age"} {
		if fields[path] != nil {
			fmt.Println(path, "needs attention")
		}
	}
}
```

With `Name: "Al"`, a valid address and `Age: 200`, the loop reports both
`Name` and `Age`. The map retains the first validation failure for each
Go path, including nested paths such as `Items[2].SKU`. An invalid target
has no field path. Use the original error to decide whether validation
succeeded even when the map is empty.

## Forms

For a request, pass the combined call's error to `forms.FieldErrors`.
It includes conversion and required-field errors from binding. These can
be missing from `valex.FieldErrors` alone. See [HTTP status and field
precedence](forms.md#errors).
