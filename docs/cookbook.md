# Cookbook

[Find a working example](#find-an-example) for protecting a stored value,
combining rules, cleaning input or helping someone correct a form.

## Introduction

When a proposed change fails, you may need to keep the value that
already works. When someone submits a form, you may need to return
several field errors so they can fix everything in one go.

The first recipe uses **only the core API** to protect a booking.
The others show independent choices. You can combine ready-made
validators without tags, write your own tag directive without the
catalog, or opt into HTTP form handling. Each recipe stands alone.

### Prerequisites

You'll need a plain-text editor, Go 1.22 or newer and internet access
for the initial downloads. The HTTP programs use in-memory requests.
They don't need a running server.

1. [Open a terminal in a fresh folder](quick-start.md#prepare-a-working-folder)
   and [add Valex v0.3.0](quick-start.md#add-valex-to-your-program).
   Stop when you see `go.mod` and `go.sum`. Use a separate folder for
   each recipe so you can keep your edits.
2. Right-click the recipe's GitHub link and choose **Save Link As**,
   or copy the complete program where provided. Save it as `main.go`
   beside `go.mod`. Check the folder with `pwd` and the filename with
   `ls`. If you see `main.go.txt`, remove the extra extension.
3. Run `go run main.go` in that folder. After each edit, save and repeat
   the command. If Go can't find the module, reopen the terminal in
   the folder that contains both `go.mod` and `main.go`.

<!-- recipes -->
## Find an example

1. [Keep the last valid value](#keep-the-last-valid-value)
2. [Combine checks in Go](#combine-checks-in-go)
3. [Isolate a rule set](#isolate-a-rule-set)
4. [Normalize a username](#normalize-a-username)
5. [Add a rule for pairs of seats](#add-a-rule-for-pairs-of-seats)
6. [Report form errors](#report-form-errors)
7. [Validate a POST request](#validate-a-post-request)
<!-- /recipes -->

---

**Example 1 of 7**

## Keep the last valid value

A meeting room is reserved from 09:00 to 11:00. Someone tries to
move it to the afternoon but enters 14:00 as the start and 13:00 as
the end. Each hour makes sense on its own. You need to check the
pair before giving up the morning reservation.

Use the core API with `Booking` as the value type. Your function can
see both fields, and `Set` can accept or reject the whole change.
The example uses whole hours on the same day. It needs no tags,
catalog rules or forms.

[Prepare a module](#prerequisites), save this complete program as
`main.go` and run `go run main.go`.

<!-- valex:booking -->
```go
// Booking checks a proposed change as a whole before replacing a reservation.
package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/valex"
)

type Booking struct {
	Start, End int
}

func main() {
	ordered := valex.ValidatorFunc[Booking](func(b Booking) error {
		if b.End <= b.Start {
			return errors.New("end must be after start")
		}
		return nil
	})

	room := valex.ValidatedValue[Booking]{Validator: ordered}
	if err := room.Set(Booking{Start: 9, End: 11}); err != nil {
		fmt.Println(err)
		return
	}
	if err := room.Set(Booking{Start: 14, End: 13}); err != nil {
		fmt.Println("change rejected:", err)
	}
	current := room.Get()
	fmt.Printf("reserved: %02d:00 to %02d:00\n", current.Start, current.End)
}
```
<!-- end -->

<!-- valex:booking-output -->
```text
change rejected: end must be after start
reserved: 09:00 to 11:00
```
<!-- end -->

The last line comes from `Get`. Neither hour changed. Now change
`End: 13` to `End: 16` and run again. The only line should be
`reserved: 14:00 to 16:00`. Both hours changed together.

If you only need to check that a proposed interval is in order,
you can call `ordered.Validate(proposed)` directly. Use
[ValidatedValue](programmatic.md#validatedvalue) when the rule
should guard every assignment.

---

**Example 2 of 7**

## Combine checks in Go

A booking import uses zero for a missing seat count. A missing
count and a request for 101 seats both need attention in a 100-seat
room. Only the first calls for asking how many seats are needed.
The optional `validators` package supplies both checks. Call them
directly in Go, with the more specific check first so it can explain
the zero. No tag registration is needed.

[Prepare a module](#prerequisites), save this complete program as
`main.go` and run `go run main.go`.

<!-- valex:seats -->
```go
// Seats gives a missing count a different message from an out-of-range count.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

func main() {
	seats := &validators.CompositeValidator[int]{
		Validators: []valex.Validator[int]{
			&validators.NonZeroValidator[int]{},
			&validators.IntRangeValidator{Min: 1, Max: 100},
		},
	}
	for _, n := range []int{0, 100, 101} {
		if err := seats.Validate(n); err != nil {
			fmt.Printf("%d: %v\n", n, err)
			continue
		}
		fmt.Printf("%d: accepted\n", n)
	}
}
```
<!-- end -->

<!-- valex:seats-output -->
```text
0: value is zero
100: accepted
101: value 101 is out of range [1, 100]
```
<!-- end -->

`CompositeValidator` stops on the first failure. Swap the two entries
inside `Validators` and run again. Now the first line reads
`0: value 0 is out of range [1, 100]`. The same counts pass, but you've
lost the distinction between missing and out of range.

---

**Example 3 of 7**

## Isolate a rule set

Two importers use the same contact type. You want a test for the
supplier importer to catch a missing registration even if the customer
importer has already registered the rule. Give each its own registry.

[Prepare a module](#prerequisites), save this complete program as
`main.go` and run `go run main.go`. Both importers receive the same
valid address.

<!-- valex:registries -->
```go
// Registries checks whether two importers can use the same directive independently.
package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

type Contact struct {
	Email string `val:"email"`
}

func check(source string, reg *valex.Registry) {
	in := Contact{Email: "ada@example.com"}
	err := reg.ValidateStruct(&in)
	var unknown *valex.UnknownDirectiveError
	switch {
	case err == nil:
		fmt.Println(source, "accepted")
	case errors.As(err, &unknown):
		fmt.Println(source, "missing email directive")
	default:
		fmt.Println(source, err)
	}
}

func main() {
	customers := valex.NewRegistry()
	suppliers := valex.NewRegistry()
	valex.MustRegisterDirectiveTo(customers, &validators.EmailValidator{})

	check("customers", customers)
	check("suppliers", suppliers)
}
```
<!-- end -->

<!-- valex:registries-output -->
```text
customers accepted
suppliers missing email directive
```
<!-- end -->

The supplier registry can't find `email`. The program recognizes
`UnknownDirectiveError` so the person who supplied the address won't
be asked to correct it.

In `main`, add this line immediately after the customer registration.

```go
valex.MustRegisterDirectiveTo(suppliers, &validators.EmailValidator{})
```

Run again. You should now see `suppliers accepted` on the second line.
The same name can belong to both [registries](struct-tags.md#registries).

---

**Example 4 of 7**

## Normalize a username

People sometimes paste a username with spaces around it. If you store
the trimmed, lowercase name, measuring the pasted text can reject a
name that would fit. Run the length check on the value you plan to keep.

[Prepare a module](#prerequisites), save [main.go on GitHub](https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/chained/main.go)
and run `go run main.go`. The program defines `trim` and `lower`.
Each writes its result back to `Username` before the next operation.
The built-in `max` rule allows up to 12 bytes.

<!-- valex:chained -->
```text
normalized to "ada"
rejected: tag "val" error: directive processing field "Username" directive "max": value thelongestusername exceeds maximum length 12
```
<!-- end -->

Change `size=12` to `size=3`. The padded first name still passes because
`ada` takes three bytes. Now replace `trim;lower;max,size=3` with
`max,size=3;trim;lower` and run again. Both entries fail. The first
check now sees seven bytes, including the spaces.

A failed check leaves earlier edits in place. If you need the original,
[validate a separate copy](struct-tags.md#chaining-directives).

---

**Example 5 of 7**

## Add a rule for pairs of seats

A venue sells tickets in pairs. A range check can limit the number of
seats, but it can't tell whether every seat has a partner. A custom
directive lets you name that condition and reuse it on integer fields.
This program uses the tag integration with your own rule. It has no
dependency on the validator catalog.

[Prepare a module](#prerequisites), save [main.go on GitHub](https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/custom-directive/main.go)
and run `go run main.go`. The program registers `even`, then checks
orders for four and three seats.

<!-- valex:custom -->
```text
<nil>
tag "val" error: directive processing field "Seats" directive "even": value 3 is not even
```
<!-- end -->

`<nil>` means four passed. The directive returns an error when division
by two leaves a remainder. Change `Seats: 3` to `Seats: 0` and run again.
Both lines now say `<nil>`. Zero is even. For an actual sale, also
[chain a registered minimum rule](struct-tags.md#chaining-directives)
such as `minint,min=2;even` to require at least one pair.

---

**Example 6 of 7**

## Report form errors

A signup form asks for a screen name of at least three bytes and an age
from 18 through 120. Someone enters `Al` and `abc`. If you report only
the unreadable age, they can correct it, submit again and only then
learn that the name is too short.

[Prepare a module](#prerequisites), save [main.go on GitHub](https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/signup/main.go)
or the program below and run `go run main.go`. Each request runs twice.
`first` stops at the first failure and `all` collects problems across
fields. The program sorts the field names so you can compare the lines.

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

Why does the first result mention `Age` when `Name` comes first in the
struct? Binding converts request text to Go values before any validation
rule runs. `Al` fits in a string. `abc` can't become an integer, so
`first` stops before checking the name.

![The name binds but fails the length rule. The age fails conversion and its remaining zero also fails the range rule. Only the conversion error survives for Age in the field map.](assets/signup.svg)

In `all` mode the failed conversion leaves the new struct's age at zero.
The range rule rejects zero too. [FieldErrors](forms.md#every-error-at-once)
keeps the conversion error for `Age` so you can ask for a number without
claiming the person entered zero.

With `age=16` both fields bind, so `first` reaches the name rule. Replace
`name=Al&age=16` with `name=Ada&age=16` and run again. Both modes now
report `422 [Age]` for that request. This time the number is readable
and below the minimum.

---

**Example 7 of 7**

## Validate a POST request

A signup page sends a screen name and an email address in a form body.
Two submissions with the same name can have different outcomes. A test
that prints only the name and HTTP status can hide which field failed.

[Prepare a module](#prerequisites), save [main.go on GitHub](https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/forms/main.go)
and run `go run main.go`. The program encodes the fields, sets the form
content type and passes each request to `forms.Validate`.

<!-- valex:forms -->
```text
name="Gopher" accepted
name="Al" rejected (HTTP 422)
name="Gopher" rejected (HTTP 422)
```
<!-- end -->

The second submission has a short name. In the third, `Gopher` passes
but `not-an-email` fails. Replace that address with `ada@example.com`
and run again. The final line now matches the first.

Use [field errors](forms.md#every-error-at-once) to choose feedback for
each input. Save the submission only after the [form call succeeds](forms.md#lifecycle-hooks).
