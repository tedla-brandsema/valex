# Valex

[![Go Reference](https://pkg.go.dev/badge/github.com/tedla-brandsema/valex.svg)](https://pkg.go.dev/github.com/tedla-brandsema/valex)
[![CI](https://github.com/tedla-brandsema/valex/actions/workflows/ci.yml/badge.svg)](https://github.com/tedla-brandsema/valex/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/tedla-brandsema/valex)](https://goreportcard.com/report/github.com/tedla-brandsema/valex)
[![License:MIT](https://img.shields.io/badge/License-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)

*Valex* is an extensible validation library for Go. It pairs a small, dependency-light
validation **engine** with opt-in packages for a ready-made directive catalog and HTTP
form binding, so you depend only on what you use.

[Overview](docs/index.md) · [Learn](docs/quick-start.md) · [Reference](docs/index.md#reference) · [Cookbook](docs/cookbook.md) · [Architecture](docs/architecture.md)

## Installation

Use Go 1.22 or later. To install the latest tagged release in your module,
run `go get github.com/tedla-brandsema/valex@v0.3.0`. The current checkout
includes [unreleased fixes](CHANGELOG.md#unreleased) for HTTP binding,
configuration errors and URL validation.

## Try it

Run `go run ./examples/validate-struct` from the repository root. The first
user passes. The second fails a minimum length check. The third fails an age
range check. [Follow the example](docs/quick-start.md) to see how to
register exactly those rules.

| When you need to… | Use |
| --- | --- |
| Guard a value or check struct tags | [valex](docs/programmatic.md) |
| Register ready-made validation rules | [valex/validators](docs/struct-tags.md#the-catalog) |
| Bind and validate an HTTP request | [valex/forms](docs/forms.md) |

## Examples

The [six runnable examples](examples/README.md) include a [signup comparison](examples/signup/)
that submits the same form in first-error and accumulated modes.
See [pkg.go.dev](https://pkg.go.dev/github.com/tedla-brandsema/valex)
for signatures and testable Go examples.

## Built-in directives

The built-in rules are opt-in. Register each once on the registry that will
validate your data. See [registration](docs/struct-tags.md#registering-directives)
and [generic validators](docs/programmatic.md#ready-made-validators).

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
