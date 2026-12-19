# Learn · Validate the same users two ways

A signup requires a name of at least three bytes, a valid email address
and an age from 0 through 120. Choose either program. Both check the same
three users. Run them from the repository root or [install Valex](../README.md#installation)
and save one program as `main.go`.

## Programmatic validation

Run `go run ./examples/untagged`. The struct contains only data. A
`ValidatorFunc[User]` takes the whole user, so you can also compare fields
or select a rule at runtime. Here we call three ready-made validators in
order and add the field name to each error ourselves.

<!-- valex:untagged -->
```go
// Untagged checks a whole User in Go without registering directives.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

type User struct {
	Name  string
	Email string
	Age   int
}

func main() {
	name := &validators.MinLengthValidator{Size: 3}
	email := &validators.EmailValidator{}
	age := &validators.IntRangeValidator{Min: 0, Max: 120}

	check := valex.ValidatorFunc[User](func(u User) error {
		if err := name.Validate(u.Name); err != nil {
			return fmt.Errorf("Name: %w", err)
		}
		if err := email.Validate(u.Email); err != nil {
			return fmt.Errorf("Email: %w", err)
		}
		if err := age.Validate(u.Age); err != nil {
			return fmt.Errorf("Age: %w", err)
		}
		return nil
	})

	users := []User{
		{Name: "Gopher", Email: "gopher@example.com", Age: 30},
		{Name: "Al", Email: "gopher@example.com", Age: 30},
		{Name: "Gopher", Email: "gopher@example.com", Age: 200},
	}
	for _, u := range users {
		if err := check.Validate(u); err != nil {
			fmt.Printf("%q invalid: %v\n", u.Name, err)
			continue
		}
		fmt.Printf("%q valid\n", u.Name)
	}
}
```
<!-- end -->

<!-- valex:untagged-output -->
```text
"Gopher" valid
"Al" invalid: Name: value Al is shorter than minimum length 3
"Gopher" invalid: Age: value 200 is out of range [0, 120]
```
<!-- end -->

The first error ends the check because the function returns at that point.
You can change the order or collect errors yourself. If all you need is the
age check, call `age.Validate(200)` directly. See [programmatic validation](programmatic.md)
for composition and guarded assignment.

## Tag-based validation

Run `go run ./examples/validate-struct`. This time the bounds live on the
fields. Tagex reads them and dispatches the registered directives. Compare
the resulting field and directive names with the errors above.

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

Give the second user an age of 200 in both programs. The Go function returns at the name check. `ValidateStruct` still reports
`Name` first. Use `ValidateStructAll` and inspect [field errors](errors.md#collecting-every-field-error)
to get both paths. For a live comparison, [run the signup form](cookbook.md#report-form-errors).

Next, [normalize before checking](cookbook.md#normalize-a-username) or
[see how an isolated registry works](architecture.md#which-rules-run).
