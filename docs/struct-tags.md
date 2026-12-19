# Struct-tag validation

Valex's optional tag integration lets you keep rules next to the fields
they govern. Call `ValidateStruct` or `ValidateStructAll` to run them.

## Introduction

When several callers accept the same record, listing checks in each caller
makes it easy to miss one. A `val` tag names a rule on the field itself.
A registry connects that name to the Go implementation. Each caller
can now validate the record in one call.

The [tagged signup program](validating-records.md#tag-based-validation)
uses the optional validator catalog. You can also [write your own
directive](cookbook.md#add-a-rule-for-pairs-of-seats) without that package.
If you can't edit the type or need to compare fields, you can
[validate the whole record in Go](programmatic.md#validate-a-whole-struct).

```go
type User struct {
	Name  string `val:"min,size=3"`
	Email string `val:"email"`
	Age   int    `val:"rangeint,min=0,max=120"`
}
```

After [registration](#registering-directives), pass a non-nil pointer
to a struct to `valex.ValidateStruct(&user)`. It checks tagged fields,
including those in nested structs, and returns `nil` or the first
[error](errors.md). Use `ValidateStructAll` to collect failures across
fields.

## The tag grammar

```text
val:"<directive>,<arg>=<value>,<arg>=<value>"
```

Start with the directive name. Supply any parameters as comma-separated
`key=value` pairs. For example, `rangeint,min=0,max=120` configures the
inclusive integer range. For a list, separate items with pipes as in
`val:"oneof,values=draft|sent|paid"`.

## Chaining directives

Separate operations with `;`. Each one sees the result of the previous
one. With `alphanum` and `min` registered, this field must contain only
ASCII letters or digits and be at least three bytes long.

```go
type Login struct {
	User string `val:"alphanum;min,size=3"`
}
```

The first failure stops the chain, including during `ValidateStructAll`.
Empty segments are skipped. Each segment receives its own shallow copy
of the registered directive for parameter binding. References inside
that copy can still point to shared data.

Order also determines which value you test. A custom `trim` directive
can write back a shorter string. With `trim;min,size=3` a padded
two-letter name fails. With `min,size=3;trim` the spaces can make it
pass. [Try changing the order](cookbook.md#normalize-a-username).

Neither mode rolls back a write if a later check fails. For an
all-or-nothing update, validate an independent copy and keep it only
after success. Copy any shared slices, maps or pointed-to data that
your directives can change.

## Quoting parameter values

The first `=` separates a key from its value. Later equals signs can
remain in the value. To include a comma, a semicolon or significant
outer whitespace, enclose the value in single quotes. Double an interior
single quote to keep it. A quoted empty string such as `sep=''`
supplies an explicit empty value.

```go
type Rule struct {
	Code string `val:"regex,pattern='^[a-z]{1,3}$'"`
}
```

Register `RegexValidator` for this example. The quotes keep the comma
inside the regular expression. The anchors
require the whole code to match. To pass a backslash to the regular expression,
double it in the Go tag (`pattern='^\\d{1,3}$'`). Go unquotes the tag
before Valex reads it.

## Registering directives

Importing `validators` leaves the registry empty. Register the three
rules for `User` once before validating the first record.

```go
func init() {
	valex.MustRegisterDirective(&validators.MinLengthValidator{})
	valex.MustRegisterDirective(&validators.EmailValidator{})
	valex.MustRegisterDirective(&validators.IntRangeValidator{})
}
```

Go infers the field type from each directive. `MustRegisterDirective`
panics for a blank name (`*valex.EmptyDirectiveNameError`) or a name
already registered (`*valex.DuplicateDirectiveError`). Use
`RegisterDirective` to receive the error and handle it yourself.

## The catalog

Look up the Go field type, then find the directive name. The **Registers**
column gives the type from `valex/validators`. Register a pointer to that
type and supply the parameters on the field. For [direct calls](programmatic.md#ready-made-validators),
set the validator's fields in Go and call `Validate` without registration.

**URL version difference.** On v0.3.0 the `url` rule uses
`url.ParseRequestURI` and accepts paths such as `/help`. The
[checkout](../CHANGELOG.md#unreleased) also requires an absolute URL.
`https://example.com/help` passes both. If you require a particular
scheme or host, check it separately.

### int

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `rangeint` | `IntRangeValidator` | `min`, `max` | inclusive range |
| `minint` | `MinIntValidator` | `min` | `value >= min` |
| `maxint` | `MaxIntValidator` | `max` | `value <= max` |
| `posint` | `NonNegativeIntValidator` | None | non-negative |
| `negint` | `NonPositiveIntValidator` | None | non-positive |
| `!zeroint` | `NonZeroIntValidator` | None | not zero |
| `oneofint` | `OneOfIntValidator` | `values` | one of a pipe-separated list |

### float64

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `rangefloat` | `Float64RangeValidator` | `min`, `max` | inclusive range |
| `minfloat` | `MinFloat64Validator` | `min` | `value >= min` |
| `maxfloat` | `MaxFloat64Validator` | `max` | `value <= max` |
| `posfloat` | `NonNegativeFloat64Validator` | None | non-negative |
| `negfloat` | `NonPositiveFloat64Validator` | None | non-positive |
| `!zerofloat` | `NonZeroFloat64Validator` | None | not zero |
| `oneoffloat` | `OneOfFloat64Validator` | `values` | one of a pipe-separated list |

### string

The `min`, `max` and `len` rules use the byte length of a Go string.
For example, `Zoë` has three Unicode code points and four UTF-8 bytes.
Use a custom directive for a limit on code points.

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `url` | `UrlValidator` | None | request URI on v0.3.0, absolute URL in this checkout |
| `email` | `EmailValidator` | None | address accepted by `mail.ParseAddress` |
| `!empty` | `NonEmptyStringValidator` | None | non-empty |
| `min` | `MinLengthValidator` | `size` | `length >= size` |
| `max` | `MaxLengthValidator` | `size` | `length <= size` |
| `len` | `LengthRangeValidator` | `min`, `max` | length within `[min, max]` |
| `regex` | `RegexValidator` | `pattern` | matches regular expression |
| `prefix` | `PrefixValidator` | `value` | has prefix |
| `suffix` | `SuffixValidator` | `value` | has suffix |
| `contains` | `ContainsValidator` | `value` | contains substring |
| `oneof` | `OneOfStringValidator` | `values` | one of a pipe-separated list |
| `alphanum` | `AlphaNumericValidator` | None | one or more ASCII letters or digits |
| `mac` | `MACAddressValidator` | None | valid MAC address |
| `ip` | `IpValidator` | None | valid IP address |
| `ipv4` | `IPv4Validator` | None | valid IPv4 address |
| `ipv6` | `IPv6Validator` | None | valid IPv6 address |
| `hostname` | `HostnameValidator` | None | valid hostname |
| `cidr` | `IPCIDRValidator` | None | valid CIDR notation |
| `uuid` | `UUIDValidator` | `version` (`4`) | UUID with required variant and matching version (default 4) |
| `base64` | `Base64Validator` | None | nonempty standard Base64 with or without padding |
| `hex` | `HexValidator` | None | valid hex (optional `0x`) |
| `xml` | `XMLValidator` | None | XML decoder reads at least one element without errors |
| `json` | `JSONValidator` | None | valid JSON |
| `time` | `TimeValidator` | `format` (`RFC3339`) | valid time for the layout |

### time.Time, time.Duration, net.IP, url.URL

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `!zerotime` | `NonZeroTimeValidator` | None | time is not zero |
| `beforetime` | `TimeBeforeValidator` | `before` | before the given RFC3339 time |
| `aftertime` | `TimeAfterValidator` | `after` | after the given RFC3339 time |
| `betweentime` | `TimeBetweenValidator` | `start`, `end` | within `[start, end]` (RFC3339) |
| `posduration` | `PositiveDurationValidator` | None | duration is positive |
| `!zeroduration` | `NonZeroDurationValidator` | None | duration is not zero |
| `!zeroip` | `NonZeroIPValidator` | None | IP is not zero/unspecified |
| `iprange` | `IPRangeValidator` | `start`, `end` | IP within `[start, end]` |
| `!zerourl` | `NonZeroURLValidator` | None | URL is not the zero value |

## Custom directives

Implement `tagex.Directive[T]` for the field type `T`. This fragment
defines the [seat pairing rule](cookbook.md#add-a-rule-for-pairs-of-seats)
for integers.

```go
type EvenDirective struct{}

func (*EvenDirective) Name() string              { return "even" }
func (*EvenDirective) Mode() tagex.DirectiveMode { return tagex.EvalMode }
func (*EvenDirective) Handle(n int) (int, error) {
	if n%2 != 0 {
		return n, fmt.Errorf("value %d is not even", n)
	}
	return n, nil
}

func init() {
	valex.MustRegisterDirective(&EvenDirective{})
}
```

- `Name()` is the tag name (`val:"even"`).
- `Mode()` is `tagex.EvalMode` to validate, or `tagex.MutMode` to write `Handle`'s
  return value back to the field (normalization).
- Parameters are declared by tagging the directive's own fields with `param`
  (a `Size int` field tagged `param:"size"`), which Tagex fills from the tag
  args before `Handle` runs.

For mutation, parameters, and conversion details, see the
[tagex directive](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/directives.md)
and [parameter](https://github.com/tedla-brandsema/tagex/blob/v0.5.0/docs/parameters.md)
guides.

## Multiple tags in one pass

`ValidateStruct` accepts extra `*tagex.Tag` values to process alongside `val` in
a single walk. On each field the supplied tags precede the registry’s `val` tag.

```go
err := valex.ValidateStruct(&data, otherTag)
```

## Concurrency

Registration and validation are safe for concurrent use. Register
at startup so each caller sees the intended set of rules. Give each
call its own record if directives can mutate it. Protect any mutable
state your custom directives share.

## Registries

Package-level calls share the process default. For a library or a test
that needs independent rules, create an empty registry with `NewRegistry`.
Register each directive with `RegisterDirectiveTo` or
`MustRegisterDirectiveTo` and call validation on that registry.

```go
reg := valex.NewRegistry()
valex.MustRegisterDirectiveTo(reg, &validators.EmailValidator{})
contact := struct {
	Email string `val:"email"`
}{Email: "ada@example.com"}
err := reg.ValidateStruct(&contact)
```

A private registry doesn't inherit the default's rules. The same
name can have different implementations in different registries.
[Run two registries side by side](cookbook.md#isolate-a-rule-set)
or pass one to [forms.ValidateWith](forms.md#validate).
