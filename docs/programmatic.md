# Programmatic validation

The core `valex` package lets you check values, compare fields and guard
updates with your own Go functions. You can use it without the validator
catalog, struct tags or HTTP forms.

## Introduction

Some rules describe a relationship. A booking can start and end on
valid dates and still finish before it starts. Giving a validator the
whole booking lets it compare both values in a single call.

A validator can accept any Go type `T`. The following reference
fragments use the interface from `valex`. See the [Quickstart](quick-start.md)
for a complete program with imports.

```go
type Validator[T any] interface {
	Validate(val T) error
}
```

Return `nil` to accept the value. Return an error to explain why it
failed. No registration is needed.

## ValidatorFunc

`ValidatorFunc[T]` adapts a plain function to `Validator[T]`, so you don't need a
named type for a one-off rule.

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

Here the booking must occupy a positive interval. `After` rejects
equal times as well as a reversed interval.

```go
type Booking struct {
	Start time.Time
	End   time.Time
}

check := valex.ValidatorFunc[Booking](func(b Booking) error {
	if !b.End.After(b.Start) {
		return errors.New("end must be after start")
	}
	return nil
})
```

Call `check.Validate(booking)` before saving the record. The
[booking recipe](cookbook.md#keep-the-last-valid-value) uses whole hours
to demonstrate the same rule when an existing record changes.

## ValidatedValue

Use `ValidatedValue[T]` when a rejected update must leave the last
accepted value available. The [Quickstart](quick-start.md)
checks the error from each call to `Set`.

```go
positive := valex.ValidatorFunc[int](func(n int) error {
	if n <= 0 {
		return errors.New("must be positive")
	}
	return nil
})
v := valex.ValidatedValue[int]{Validator: positive}
```

After `v.Set(42)` succeeds, `v.Set(-1)` returns the rule's error and
`v.Get()` still returns 42. A missing validator causes `Set` to return
`valex.ErrNoValidator`. Before the first successful assignment, `Get`
returns the zero value of `T`, which may itself fail your rule.
`String` formats the stored value with `%v`.

Assignment follows Go's usual copying rules. If the stored value contains
a slice, map or pointer, another reference can change its contents
without calling `Set`. Copy shared data when you need independent values.
Synchronize concurrent reads and writes yourself.

The stored field is private. JSON can't restore it or reconstruct the
validator. Decode into a plain value, then call `Set` to check it.

## MustValidate

`MustValidate` returns the value on success and panics on failure.
Reserve it for invariants such as a fixed port in a test fixture.
For user input, call `Validate` and handle the error.

```go
inRange := valex.ValidatorFunc[int](func(port int) error {
	if port < 1 || port > 65535 {
		return errors.New("port outside 1 through 65535")
	}
	return nil
})
port := valex.MustValidate(8080, inRange) // returns 8080, or panics
```

## Ready-made validators

If you prefer an existing check, import the optional
`github.com/tedla-brandsema/valex/validators` package. The
[signup example](validating-records.md#programmatic-validation) uses
three of its rules without tags.

You can call every built-in [catalog rule](struct-tags.md#the-catalog)
directly. Set its fields in Go. Use a pointer when passing a rule as a
`valex.Validator[T]` because its `Validate` method has a pointer receiver.

`valex/validators` also provides three generic validators for direct use.

- `CmpRangeValidator[T cmp.Ordered]` checks the inclusive `[Min, Max]` range for any ordered type.
- `NonZeroValidator[T]` rejects the zero value of its type.
- `CompositeValidator[T cmp.Ordered]` runs several validators in order, returning the first failure.

```go
ageOK := validators.CmpRangeValidator[int]{Min: 0, Max: 120}
err := ageOK.Validate(200) // out of range
```

For a working combination of generic and catalog rules, see the
[composition recipe](cookbook.md#combine-checks-in-go).
