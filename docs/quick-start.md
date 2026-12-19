# Learn · Validate three users

A signup requires a name of at least three bytes, an email address
and an age between 0 and 120. Run `go run ./examples/validate-struct` from
the repository root with Go 1.22 or later. To use the example in your own
module, [install Valex](../README.md#installation) and save the program as
`main.go`.

## Register the rules

Read the `init` function first. It registers three directives. The struct
fields then refer to those rules by name. Importing the catalog alone leaves
the registry empty.

<!-- valex:struct -->
```go
// Validate-struct registers catalog directives and validates a struct with the
// "val" tag.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

// Register the directives the struct uses. The engine ships none of its own.
func init() {
	valex.MustRegisterDirective(&validators.MinLengthValidator{})
	valex.MustRegisterDirective(&validators.EmailValidator{})
	valex.MustRegisterDirective(&validators.IntRangeValidator{})
}

type User struct {
	Name  string `val:"min,size=3"`
	Email string `val:"email"`
	Age   int    `val:"rangeint,min=0,max=120"`
}

func main() {
	users := []User{
		{Name: "Gopher", Email: "gopher@example.com", Age: 30},
		{Name: "Al", Email: "gopher@example.com", Age: 30},
		{Name: "Gopher", Email: "gopher@example.com", Age: 200},
	}

	for _, u := range users {
		if err := valex.ValidateStruct(&u); err != nil {
			fmt.Printf("%q invalid: %v\n", u.Name, err)
			continue
		}
		fmt.Printf("%q valid\n", u.Name)
	}
}
```
<!-- end -->

## Predict the result

The first user meets every rule. The next two change one input each.
Which field will the error identify?

<!-- valex:struct-output -->
```text
"Gopher" valid
"Al" invalid: tag "val" error: directive processing field "Name" directive "min": value Al is shorter than minimum length 3
"Gopher" invalid: tag "val" error: directive processing field "Age" directive "rangeint": value 200 is out of range [0, 120]
```
<!-- end -->

The `Name` field uses `min,size=3`. The tag selects the minimum length
rule and supplies its bound. The rule uses Go’s `len` on a string.
For example, UTF-8 `"Zoë"` occupies four bytes even though you see three letters. The `Age` field uses a different rule for
an integer. Find the type and parameters for each in [the catalog](struct-tags.md#the-catalog).

## Try two failures

Give the second user an age of 200 as well. `ValidateStruct` still reports
`Name` first. Use `ValidateStructAll` and inspect [field errors](errors.md#collecting-every-field-error)
to get both paths. For a live comparison, [run the signup form](cookbook.md#report-form-errors).

Next, [normalize before checking](cookbook.md#normalize-a-username) or
[see how an isolated registry works](architecture.md#which-rules-run).
