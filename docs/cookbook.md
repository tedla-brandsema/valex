# Valex cookbook

Run the commands from the repository root. Each output block comes from
a checked example.

## Keep the last valid value

Run `go run ./examples/programmatic`. The [positive number rule](../examples/programmatic/main.go)
accepts 42, then rejects an attempt to store -1.

<!-- valex:programmatic -->
```text
stored: 42
rejected -1: must be positive
still: 42
```
<!-- end -->

Use [guarded assignment](programmatic.md#validatedvalue) for in-memory state.
For incoming JSON, decode into an ordinary struct and validate it before
replacing existing state.

## Combine checks in Go

Suppose a seat count must be between 1 and 100. Combine two validators
without registering either one. `CompositeValidator` passes the same
integer to each validator in order and returns the first error.

```go
seats := &validators.CompositeValidator[int]{
    Validators: []valex.Validator[int]{
        &validators.NonZeroValidator[int]{},
        &validators.IntRangeValidator{Min: 1, Max: 100},
    },
}
err := seats.Validate(0) // value is zero
```

Zero fails the first check. A negative count reaches the range check.
To validate [an entire struct in Go](quick-start.md#programmatic-validation),
use `ValidatorFunc[T]`, which accepts any type. `CompositeValidator[T]`
requires an ordered type.

## Isolate a rule set

Create a registry with `valex.NewRegistry()` when a library or test needs
its own rules. Register each directive with `valex.MustRegisterDirectiveTo`.
Pass that same registry to `forms.ValidateWith` or `forms.ValidateAllWith`.
The [signup program below](#report-form-errors) uses both calls. To see the same
directive succeed in one registry and fail in another, run
`go test ./forms -run '^TestValidateWithIsolatedRegistry$' -v`.

## Normalize a username

Run `go run ./examples/chained`. The [program](../examples/chained/main.go)
registers two custom mutations, `trim` and `lower`, then applies the catalog's
`max` check. The error quotes the transformed username.

<!-- valex:chained -->
```text
normalized to "ada"
rejected: tag "val" error: directive processing field "Username" directive "max": value thelongestusername exceeds maximum length 12
```
<!-- end -->

If a later rule fails, earlier mutations remain. See [why order matters](architecture.md#which-rules-run).

## Add a rule for pairs of seats

Run `go run ./examples/custom-directive`. The [even directive](../examples/custom-directive/main.go)
checks an integer without changing it. The program prints the errors for
four seats and then three.

<!-- valex:custom -->
```text
<nil>
tag "val" error: directive processing field "Seats" directive "even": value 3 is not even
```
<!-- end -->

## Report form errors

Run `go run ./examples/signup`. Each request uses a fresh destination.
The two modes share an isolated registry. Compare `age=abc` with `age=16`.

![With name Al and age abc, binding fails for Age. Accumulated validation adds Name. The field map keeps the Age conversion error.](assets/signup.svg)

<!-- valex:signup -->
```go
// Signup compares first-error and accumulated validation on identical requests.
package main

import (
	"fmt"
	"net/http/httptest"
	"sort"
	"strings"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/forms"
	"github.com/tedla-brandsema/valex/validators"
)

type Signup struct {
	Name string `field:"name" val:"min,size=3"`
	Age  int    `field:"age" val:"rangeint,min=18,max=120"`
}

func main() {
	reg := valex.NewRegistry()
	valex.MustRegisterDirectiveTo(reg, &validators.MinLengthValidator{})
	valex.MustRegisterDirectiveTo(reg, &validators.IntRangeValidator{})

	for _, query := range []string{"name=Al&age=abc", "name=Al&age=16", "name=Ada&age=25"} {
		for _, mode := range []string{"first", "all"} {
			validate := forms.ValidateWith
			if mode == "all" {
				validate = forms.ValidateAllWith
			}
			req := httptest.NewRequest("GET", "/signup?"+query, nil)
			var in Signup
			err := validate(req, &in, reg)
			if err == nil {
				fmt.Printf("%s %s -> accepted\n", query, mode)
				continue
			}
			var fields []string
			for path := range forms.FieldErrors(err) {
				fields = append(fields, path)
			}
			sort.Strings(fields)
			fmt.Printf("%s %s -> %d [%s]\n", query, mode, forms.Status(err), strings.Join(fields, ", "))
		}
	}
}
```
<!-- end -->

<!-- valex:signup-output -->
```text
name=Al&age=abc first -> 422 [Age]
name=Al&age=abc all -> 422 [Age, Name]
name=Al&age=16 first -> 422 [Name]
name=Al&age=16 all -> 422 [Age, Name]
name=Ada&age=25 first -> accepted
name=Ada&age=25 all -> accepted
```
<!-- end -->

- **abc** fails conversion before any validation. First-error mode returns
  only `Age`. In accumulated mode the zero value also fails the age rule.
  The conversion error takes precedence for that field.
- **16** binds successfully. Validation starts with `Name`, so the short name
  is the first failure. Accumulated mode reports both fields again.
- **25** with Ada passes both phases. Only now should the handler save the data.

The output sorts paths for display. Map order tells you nothing about which
check ran first. Translate Go field paths to your own labels and messages.
See [HTTP status and error handling](forms.md#errors).

## Validate a POST request

Run `go run ./examples/forms` for the [POST version](../examples/forms/main.go).
It uses a request body and the application-wide registry.

<!-- valex:forms -->
```text
name="Gopher" accepted
name="Al" rejected (HTTP 422)
name="Gopher" rejected (HTTP 422)
```
<!-- end -->

If you add a persistence hook, first check [what Success guarantees](architecture.md#two-phases-of-a-form).
