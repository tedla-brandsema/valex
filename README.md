# Valex

[![Go Reference](https://pkg.go.dev/badge/github.com/tedla-brandsema/valex.svg)](https://pkg.go.dev/github.com/tedla-brandsema/valex)
[![CI](https://github.com/tedla-brandsema/valex/actions/workflows/ci.yml/badge.svg)](https://github.com/tedla-brandsema/valex/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/tedla-brandsema/valex)](https://goreportcard.com/report/github.com/tedla-brandsema/valex)
[![License:MIT](https://img.shields.io/badge/License-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)

Valex lets you define a rule once in Go and reuse it wherever your
program accepts or changes data. The core programmatic API can check
a single value, compare fields in a record or protect the last good
value when an update fails.

**The root `valex` package is enough to use your own rules.** The
`validators` catalog, struct tag integration and HTTP `forms` package
are all opt-in.

[Overview](docs/index.md) · [Quickstart](docs/quick-start.md) · [Architecture](docs/architecture.md) · [Cookbook](docs/cookbook.md) · [API reference](docs/reference.md)

## Installation

With Go 1.22 or later, run this command in the folder containing your
program's `go.mod` to add the published library.

```sh
go get github.com/tedla-brandsema/valex@v0.3.0
```

Starting from an empty folder? [Follow the Quickstart](docs/quick-start.md)
to protect a working setting with your own rule. The checkout includes [unreleased fixes](CHANGELOG.md#unreleased)
for HTTP binding, configuration errors and URL validation.

## Programmatic validation

This program uses only the core API and the Go standard library. The
`positive` rule can check an integer directly with `positive.Validate(n)`.
Giving the same rule to `ValidatedValue` makes every `Set` check the
proposed count before replacing the current one.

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

From the Valex repository root, run `go run ./examples/programmatic`.
The update to -1 fails and `Get` still returns 42. To guard a whole
record, [use a function that compares two fields](docs/cookbook.md#keep-the-last-valid-value).

## Optional features

### Ready-made validators

Import `github.com/tedla-brandsema/valex/validators` to reuse a check
such as `IntRangeValidator`. Call `Validate` directly without registering
anything. The [signup example](docs/validating-records.md#programmatic-validation)
combines three catalog checks in one Go function.

### Tag-based validation

To declare rules on struct fields, register the directives you choose
and call `valex.ValidateStruct` or `valex.ValidateStructAll`. You can
[write your own directive](docs/cookbook.md#add-a-rule-for-pairs-of-seats)
without the catalog or [use catalog rules with tags](docs/validating-records.md#tag-based-validation).

### HTTP forms

Import `github.com/tedla-brandsema/valex/forms` to [bind submitted values](docs/forms.md#binding-without-an-http-handler).
Use `forms.Bind` followed by your own Go rule, or `forms.Validate` to
combine binding with tagged checks.

## Examples

The [runnable examples](examples/README.md) include a [signup comparison](examples/signup/)
that submits the same form in first-error and accumulated modes.
See [pkg.go.dev](https://pkg.go.dev/github.com/tedla-brandsema/valex)
for signatures and testable Go examples.

## Programmatic validators

The optional [validators package](docs/programmatic.md#ready-made-validators) provides
three generic validators for direct use.

| Validator | What it checks |
| --- | --- |
| `CmpRangeValidator[T]` | An ordered value falls within inclusive bounds. |
| `NonZeroValidator[T]` | A value differs from its zero value. |
| `CompositeValidator[T]` | Each rule passes for the same ordered value, stopping on the first failure. |

## Built-in directives

Each validator below also has a `Validate` method. Configure its fields
in Go for direct calls. For tags, [register the directive](docs/struct-tags.md#registering-directives)
and supply its parameters in the tag. See [the catalog](docs/struct-tags.md#the-catalog)
for URL behavior by version.

<!-- valex:catalog -->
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
<!-- end -->

## Status

Valex is **pre-1.0 (0.x)**. The API is still settling, and breaking changes bump
the minor version. See the [changelog](CHANGELOG.md) for what changed and the
full stability policy, and pin a version.

## License

This project is licensed under the MIT License. See the [LICENSE](https://github.com/tedla-brandsema/valex/blob/main/LICENSE) file for details.
