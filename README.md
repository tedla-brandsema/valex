# Valex

[![Go Reference](https://pkg.go.dev/badge/github.com/tedla-brandsema/valex.svg)](https://pkg.go.dev/github.com/tedla-brandsema/valex)
[![CI](https://github.com/tedla-brandsema/valex/actions/workflows/ci.yml/badge.svg)](https://github.com/tedla-brandsema/valex/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/tedla-brandsema/valex)](https://goreportcard.com/report/github.com/tedla-brandsema/valex)
[![License:MIT](https://img.shields.io/badge/License-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)

Valex validates Go values, including whole structs. **Struct tags are optional.**
Call a validator directly in Go, or declare rules on fields with `val` tags
and let Tagex walk the struct. Both approaches can use the same built-in checks.

[Overview](docs/index.md) · [Learn](docs/quick-start.md) · [Reference](docs/index.md#reference) · [Cookbook](docs/cookbook.md) · [Architecture](docs/architecture.md)

## Installation

Use Go 1.22 or later. To install the latest tagged release in your module,
run `go get github.com/tedla-brandsema/valex@v0.3.0`. The current checkout
includes [unreleased fixes](CHANGELOG.md#unreleased) for HTTP binding,
configuration errors and URL validation.

## Programmatic validation

Call `Validate` on a ready-made validator or write your own `ValidatorFunc[T]`.
You can pass any Go type as `T`, including an untagged struct. No directive
registration is needed.

<!-- valex:direct -->
```go
// Programmatic validates values in code with ValidatorFunc and ValidatedValue,
// without any struct tags.
package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/valex"
)

func main() {
	// A validator from a plain function: a nil return means valid.
	positive := valex.ValidatorFunc[int](func(n int) error {
		if n <= 0 {
			return errors.New("must be positive")
		}
		return nil
	})

	// ValidatedValue only stores values that pass, leaving the previous value
	// in place on failure.
	v := valex.ValidatedValue[int]{Validator: positive}

	if err := v.Set(42); err != nil {
		fmt.Println("rejected 42:", err)
	} else {
		fmt.Println("stored:", v.Get())
	}

	if err := v.Set(-1); err != nil {
		fmt.Println("rejected -1:", err)
	}
	fmt.Println("still:", v.Get())
}
```
<!-- end -->

Run `go run ./examples/programmatic` to see why the stored value stays 42.
For a whole record, [check three users in Go](docs/quick-start.md#programmatic-validation)
with `go run ./examples/untagged`.

## Tag-based validation

If you prefer to put rules on the fields, register the directives you use
and call `valex.ValidateStruct(&user)` or `valex.ValidateStructAll(&user)`.
For example, `val:"rangeint,min=0,max=120"` on an `int` field applies the
same check as `(&validators.IntRangeValidator{Min: 0, Max: 120}).Validate(user.Age)`.

Run `go run ./examples/validate-struct` to [check the same users with tags](docs/quick-start.md#tag-based-validation).
For HTTP input, [forms.Bind](docs/forms.md) lets you apply your own checks
after binding. `forms.Validate` combines binding with tag-based validation.

## Examples

The [seven runnable examples](examples/README.md) include a [signup comparison](examples/signup/)
that submits the same form in first-error and accumulated modes.
See [pkg.go.dev](https://pkg.go.dev/github.com/tedla-brandsema/valex)
for signatures and testable Go examples.

## Programmatic validators

The [validators package](docs/programmatic.md#ready-made-validators) provides
three generic validators for direct use.

| Validator | What it checks |
| --- | --- |
| `CmpRangeValidator[T]` | An ordered value falls within inclusive bounds. |
| `NonZeroValidator[T]` | A value differs from its zero value. |
| `CompositeValidator[T]` | Each rule passes for the same ordered value, stopping on the first failure. |

## Built-in directives

Each validator below also has a `Validate` method. Configure its fields
in Go for direct calls. For tags, [register the directive](docs/struct-tags.md#registering-directives)
and supply its parameters in the tag.

<!-- valex:catalog -->
### int

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `rangeint` | `IntRangeValidator` | `min`, `max` | inclusive range |
| `minint` | `MinIntValidator` | `min` | `value >= min` |
| `maxint` | `MaxIntValidator` | `max` | `value <= max` |
| `posint` | `NonNegativeIntValidator` | — | non-negative |
| `negint` | `NonPositiveIntValidator` | — | non-positive |
| `!zeroint` | `NonZeroIntValidator` | — | not zero |
| `oneofint` | `OneOfIntValidator` | `values` | one of a pipe-separated list |

### float64

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `rangefloat` | `Float64RangeValidator` | `min`, `max` | inclusive range |
| `minfloat` | `MinFloat64Validator` | `min` | `value >= min` |
| `maxfloat` | `MaxFloat64Validator` | `max` | `value <= max` |
| `posfloat` | `NonNegativeFloat64Validator` | — | non-negative |
| `negfloat` | `NonPositiveFloat64Validator` | — | non-positive |
| `!zerofloat` | `NonZeroFloat64Validator` | — | not zero |
| `oneoffloat` | `OneOfFloat64Validator` | `values` | one of a pipe-separated list |

### string

The `min`, `max` and `len` rules use the byte length of a Go string.
For a limit on Unicode code points, use a custom directive instead.

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `url` | `UrlValidator` | — | valid absolute URL |
| `email` | `EmailValidator` | — | valid email address |
| `!empty` | `NonEmptyStringValidator` | — | non-empty |
| `min` | `MinLengthValidator` | `size` | `length >= size` |
| `max` | `MaxLengthValidator` | `size` | `length <= size` |
| `len` | `LengthRangeValidator` | `min`, `max` | length within `[min, max]` |
| `regex` | `RegexValidator` | `pattern` | matches regular expression |
| `prefix` | `PrefixValidator` | `value` | has prefix |
| `suffix` | `SuffixValidator` | `value` | has suffix |
| `contains` | `ContainsValidator` | `value` | contains substring |
| `oneof` | `OneOfStringValidator` | `values` | one of a pipe-separated list |
| `alphanum` | `AlphaNumericValidator` | — | alphanumeric |
| `mac` | `MACAddressValidator` | — | valid MAC address |
| `ip` | `IpValidator` | — | valid IP address |
| `ipv4` | `IPv4Validator` | — | valid IPv4 address |
| `ipv6` | `IPv6Validator` | — | valid IPv6 address |
| `hostname` | `HostnameValidator` | — | valid hostname |
| `cidr` | `IPCIDRValidator` | — | valid CIDR notation |
| `uuid` | `UUIDValidator` | `version` (`4`) | RFC 4122 UUID, optional version |
| `base64` | `Base64Validator` | — | valid base64 (standard or raw) |
| `hex` | `HexValidator` | — | valid hex (optional `0x`) |
| `xml` | `XMLValidator` | — | well-formed XML with at least one element |
| `json` | `JSONValidator` | — | valid JSON |
| `time` | `TimeValidator` | `format` (`RFC3339`) | valid time for the layout |

### time.Time, time.Duration, net.IP, url.URL

| Tag | Registers | Params | Checks |
| --- | --- | --- | --- |
| `!zerotime` | `NonZeroTimeValidator` | — | time is not zero |
| `beforetime` | `TimeBeforeValidator` | `before` | before the given RFC3339 time |
| `aftertime` | `TimeAfterValidator` | `after` | after the given RFC3339 time |
| `betweentime` | `TimeBetweenValidator` | `start`, `end` | within `[start, end]` (RFC3339) |
| `posduration` | `PositiveDurationValidator` | — | duration is positive |
| `!zeroduration` | `NonZeroDurationValidator` | — | duration is not zero |
| `!zeroip` | `NonZeroIPValidator` | — | IP is not zero/unspecified |
| `iprange` | `IPRangeValidator` | `start`, `end` | IP within `[start, end]` |
| `!zerourl` | `NonZeroURLValidator` | — | URL is not the zero value |
<!-- end -->

## Status

Valex is **pre-1.0 (0.x)**: the API is still settling, and breaking changes bump
the minor version. See the [changelog](CHANGELOG.md) for what changed and the
full stability policy, and pin a version.

## License

This project is licensed under the MIT License – see the [LICENSE](https://github.com/tedla-brandsema/valex/blob/main/LICENSE) file for details.
