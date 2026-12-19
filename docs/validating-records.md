# Validating records

Use the optional validator catalog to check a batch of signups. Compare
calling the rules directly with letting Valex find them on tagged fields.

## Introduction

Imagine moving signups from a spreadsheet into an account system. A
mistyped age of 200 fits in an integer. The import can read it without
warning, but using it in an age report would skew the results. Guessing
what the person meant could introduce a second mistake.

For this import, flag ages outside 0 through 120 for review. The account
system also requires a screen name at least three bytes long and an email
address that Go can parse. These are choices for this system. Valex
supplies the checks, and you decide which ones to apply.

Each program uses the same three records so you can see exactly what changes
between them. The first is a good record. The second changes
only the name and the third changes only the age. Each record gets its
own result. Nothing gets stored or sent.

You can check a record with [your own Go function](programmatic.md#validate-a-whole-struct).
Here the three checks already exist in `valex/validators`, so we'll
reuse them. The first program imports that package and calls its rules
directly. The second also opts into `val` tags so Valex can identify
the failing field. Neither program needs HTTP forms.

### Prerequisites

You'll need Go 1.22 or newer, a plain-text editor and internet access
for the initial downloads. [Open a terminal in a fresh folder](quick-start.md#prepare-a-working-folder)
and [add Valex v0.3.0](quick-start.md#add-valex-to-your-program). Stop
when you see `go.mod` and `go.sum`. You can start with either program.

## Programmatic validation

Start with an ordinary `User` struct. A `ValidatorFunc[User]`
turns the function that checks one user into a rule you can call again
for each row. Each check returns `nil` on success. On failure the
function adds the field name and returns immediately. The loop then
continues with the next user.

### Run the example

Start in the [prepared module folder](#prerequisites).

**Step 1.** Right-click [main.go on GitHub](https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/untagged/main.go)
and choose **Save Link As**, or copy the complete program below into
your editor. Save it as `main.go` beside `go.mod`.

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

**Step 2.** Verify the filename and run the program.

```sh
ls
go run main.go
```

If Go can't find the file, check `pwd` and `ls`. Move the file beside
`go.mod` if it landed in Downloads. Rename `main.go.txt` to `main.go`
if your editor added an extension.

You should see three lines.

<!-- valex:untagged-output -->
```text
"Gopher" valid
"Al" invalid: Name: value Al is shorter than minimum length 3
"Gopher" invalid: Age: value 200 is out of range [0, 120]
```
<!-- end -->

The first and last users have the same name. The last line singles out
`Age`, so you know what to check against the spreadsheet. The middle
record failed because `Al` takes two bytes. A passing email check tells
you the address can be parsed. It doesn't establish that mail will arrive.

## Predict the result

The lower and upper age limits are inclusive. Which lines will change
if the last age is exactly 120?

1. In `main.go`, change only `Age: 200` to `Age: 120` and save.
2. Run `go run main.go` again. The last line should now read
   `"Gopher" valid`. The short name still fails. If the output stayed
   the same, check that you saved the file in the folder shown by `pwd`.

You now have a reusable check for a whole record. To compare two
fields in one rule, continue with [programmatic validation](programmatic.md#validate-a-whole-struct).
To see how Valex can supply the field name for you, try the optional
comparison below.

## Tag-based validation

If you control the struct, you can put each rule beside the field it
checks. A **directive** is an operation that Valex looks up by name.
For example, `rangeint` selects the integer range check and the tag
supplies its bounds.

If you're starting here, [prepare a module](#prerequisites) first.

**Step 1.** From the folder containing `go.mod`,
run `mkdir tagged`. Give the tagged program its own folder
because both programs define `main` and `User`.

**Step 2.** Save [the tagged program on GitHub](https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/validate-struct/main.go)
or the complete listing below as `tagged/main.go`. It includes the
original age of 200 even if you edited the first program.

### Register the rules

The registry starts empty. In the program below, `init` registers the
three directives before `main` runs. Passing `&u` lets Valex inspect
the fields and run their rules. There's no need to write a separate
branch for each field.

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

**Step 3.** From the folder containing `go.mod`, run the second program.

```sh
go run tagged/main.go
```

<!-- valex:struct-output -->
```text
"Gopher" valid
"Al" invalid: tag "val" error: directive processing field "Name" directive "min": value Al is shorter than minimum length 3
"Gopher" invalid: tag "val" error: directive processing field "Age" directive "rangeint": value 200 is out of range [0, 120]
```
<!-- end -->

The short name and the age of 200 fail. This time the error
identifies the tag, field and directive. If a directive is unknown,
check that its name in the tag matches a [registered rule](struct-tags.md#the-catalog)
and that its registration is in `tagged/main.go`.

## Try two failures

In `tagged/main.go`, find the row with `Name: "Al"` and change its age
from 30 to 200. Save and run `go run tagged/main.go` again. The middle
line still mentions only `Name`. The first failure stopped validation
of that user before the age check.

If you're asking someone to correct a record, showing both problems
can save a round trip. See [how to collect field errors](errors.md#collecting-every-field-error)
or [compare both modes on the same form](cookbook.md#report-form-errors).

When you're finished, you can remove the demo folder and its files.
Go keeps downloaded modules in its usual cache for reuse.
