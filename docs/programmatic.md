# Programmatic validation

`T` can be any Go type, including a struct with no tags. You decide
which values to check. Valex calls one method without looking up directives.

```go
type Validator[T any] interface {
	Validate(val T) error
}
```

A `nil` error means the value is valid. Everything else in this page is built on
that one method.

## ValidatorFunc

`ValidatorFunc[T]` adapts a plain function to `Validator[T]`, so you don't need a
named type for a one-off rule:

```go
nonEmpty := valex.ValidatorFunc[string](func(s string) error {
	if s == "" {
		return errors.New("must not be empty")
	}
	return nil
})

err := nonEmpty.Validate("") // "must not be empty"
```

## Validate a whole struct

Use `ValidatorFunc[User]` to check an existing model without changing its
definition. A single function can read more than one field. For example,
a booking validator can compare the end time with the start time. The
[untagged signup example](quick-start.md#programmatic-validation) shows how
to reuse catalog rules and wrap their errors with field names.

## ValidatedValue

`ValidatedValue[T]` wraps a value behind its validator: `Set` stores the value
only if it passes, and leaves the previous value untouched on failure.

```go
positive := valex.ValidatorFunc[int](func(n int) error {
	if n <= 0 {
		return errors.New("must be positive")
	}
	return nil
})

v := valex.ValidatedValue[int]{Validator: positive}
v.Set(42)        // nil; stored
v.Set(-1)        // "must be positive"; not stored
fmt.Println(v.Get()) // 42
```

`Set` returns `ErrNoValidator` if no `Validator` is configured. `Get` returns the
stored value and `String` formats it with `%v`.

`ValidatedValue` is an **in-memory guard**, not a serialization type. The stored
value is unexported and a decoder has no way to supply the `Validator`, so it
does not round-trip through `encoding/json`. Decode JSON into plain fields first. Pass the decoded
value to your validator, or use [ValidateStruct](struct-tags.md) if you
chose to declare rules on the fields.

## MustValidate

`MustValidate` validates and returns the value, or **panics** if it fails. Use it
for values you treat as invariants — config parsed at startup, test fixtures —
where an invalid value is a programming error, not a runtime condition:

```go
inRange := &validators.IntRangeValidator{Min: 1, Max: 65535}
port := valex.MustValidate(8080, inRange) // returns 8080, or panics
```

## Ready-made validators

You can call every built-in [catalog rule](struct-tags.md#the-catalog)
directly. Set its fields in Go. Use a pointer when passing a rule as a
`valex.Validator[T]` because its `Validate` method has a pointer receiver.

`valex/validators` also provides three generic validators for direct use.

- `CmpRangeValidator[T cmp.Ordered]` — inclusive `[Min, Max]` range for any ordered type.
- `NonZeroValidator[T]` — the value is not its zero value.
- `CompositeValidator[T cmp.Ordered]` — runs several validators in order, returning the first failure.

```go
ageOK := validators.CmpRangeValidator[int]{Min: 0, Max: 120}
err := ageOK.Validate(200) // out of range
```

For a working combination of generic and catalog rules, see the
[composition recipe](cookbook.md#combine-checks-in-go).
