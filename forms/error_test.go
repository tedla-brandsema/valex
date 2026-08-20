package forms

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/tedla-brandsema/valex"
)

// Error, Unwrap and StatusCode all guard against a nil receiver, which is only
// reachable through a typed-nil *Error — the shape a caller creates by declaring
// `var ferr *Error` and calling a method before errors.As has assigned to it.
// The guards exist so that misstep reports something instead of panicking.
func TestErrorNilReceiver(t *testing.T) {
	var e *Error

	if got := e.Error(); got != "forms: validation failed" {
		t.Errorf("nil *Error: Error() = %q, want the generic message", got)
	}
	if got := e.Unwrap(); got != nil {
		t.Errorf("nil *Error: Unwrap() = %v, want nil", got)
	}
	if got := e.StatusCode(); got != 0 {
		t.Errorf("nil *Error: StatusCode() = %d, want 0", got)
	}
}

// An *Error with no inner error takes the same generic message, so a
// zero-value envelope never renders an empty string to a client.
func TestErrorEmptyEnvelope(t *testing.T) {
	e := &Error{status: http.StatusBadRequest}

	if got := e.Error(); got != "forms: validation failed" {
		t.Errorf("empty *Error: Error() = %q, want the generic message", got)
	}
	if got := e.StatusCode(); got != http.StatusBadRequest {
		t.Errorf("empty *Error: StatusCode() = %d, want %d", got, http.StatusBadRequest)
	}
}

func TestStatusNilIsOK(t *testing.T) {
	if got := Status(nil); got != http.StatusOK {
		t.Errorf("Status(nil) = %d, want %d", got, http.StatusOK)
	}
}

// FieldErrors documents that a nil error yields a nil map, and that errors
// carrying no field are omitted — a caller ranging over the result must not have
// to special-case either.
func TestFieldErrorsWithoutFields(t *testing.T) {
	if got := FieldErrors(nil); got != nil {
		t.Errorf("FieldErrors(nil) = %v, want nil", got)
	}
	if got := FieldErrors(errors.New("parse failure")); got != nil {
		t.Errorf("FieldErrors(field-less error) = %v, want nil", got)
	}
	// The same holds once the error is inside an envelope, which is how a caller
	// actually receives it.
	envelope := &Error{status: http.StatusBadRequest, Err: errors.New("parse failure")}
	if got := FieldErrors(envelope); got != nil {
		t.Errorf("FieldErrors(envelope around field-less error) = %v, want nil", got)
	}
}

// TestValidateAllDefaultRegistry covers the package-level ValidateAll, which
// routes through the default registry. The existing accumulate tests all go
// through ValidateAllWith with an explicit registry, leaving both this entry
// point and Validator.validateAll's default-registry branch unexercised.
func TestValidateAllDefaultRegistry(t *testing.T) {
	// minlen and intrange come from internal/stub, registered on the default
	// registry by the blank import in form_test.go.
	type Signup struct {
		Name string `field:"name" val:"minlen,size=3"`
		Age  int    `field:"age" val:"intrange,min=1,max=150"`
	}

	values := url.Values{
		"name": {"Al"},  // validates wrong: too short
		"age":  {"abc"}, // binds wrong: not an int
	}

	var in Signup
	err := ValidateAll(formRequest(values), &in)
	wantStatus(t, err, http.StatusUnprocessableEntity)

	fields := FieldErrors(err)
	if len(fields) != 2 {
		t.Fatalf("FieldErrors = %v, want one entry each for Name and Age", fields)
	}
	if _, ok := fields["Name"]; !ok {
		t.Errorf("FieldErrors missing the Name validation failure: %v", fields)
	}
	// Age fails to bind and would also fail its range rule against the zero
	// value; the bind error is the one worth showing.
	ageErr, ok := fields["Age"]
	if !ok {
		t.Fatalf("FieldErrors missing Age: %v", fields)
	}
	if !strings.Contains(ageErr.Error(), `form field "Age"`) {
		t.Errorf("Age error = %v, want the binding failure to win over the range rule", ageErr)
	}
}

// A request that cannot be parsed at all is a malformed request, not a field
// problem, so it is 400 and contributes no field entries.
func TestValidateAllParseError(t *testing.T) {
	type Signup struct {
		Name string `field:"name"`
	}

	var in Signup
	err := ValidateAll(rawFormRequest("%zz"), &in)
	wantStatus(t, err, http.StatusBadRequest)

	if got := FieldErrors(err); got != nil {
		t.Errorf("FieldErrors on a parse failure = %v, want nil", got)
	}
}

// Passing something that is not a pointer to a struct is caller error, reported
// as 400 rather than panicking inside reflection.
func TestValidateAllRejectsNonPointer(t *testing.T) {
	type Signup struct {
		Name string `field:"name"`
	}

	err := ValidateAll(formRequest(url.Values{}), Signup{})
	wantStatus(t, err, http.StatusBadRequest)
	if !strings.Contains(err.Error(), "expected a pointer to a struct") {
		t.Errorf("error = %v, want it to name the misuse", err)
	}
}

// ValidateAllWith on an isolated registry must report a parse failure the same
// way the default-registry entry point does.
func TestValidateAllWithParseError(t *testing.T) {
	type Signup struct {
		Name string `field:"name"`
	}

	var in Signup
	err := ValidateAllWith(rawFormRequest("%zz"), &in, valex.NewRegistry())
	wantStatus(t, err, http.StatusBadRequest)
}

// Trusted tag configuration errors take precedence over neighboring field-level
// validation failures in accumulate mode. Otherwise errors.As would find the
// joined TagError first and misclassify the whole result as 422.
func TestValidateAllConfigErrorTakesPrecedence(t *testing.T) {
	type Input struct {
		Tags []string `field:"tags,max=0"`
		Name string   `field:"name" val:"minlen,size=3"`
	}

	values := url.Values{"name": {"Al"}}
	var input Input
	err := ValidateAll(formRequest(values), &input)
	wantStatus(t, err, http.StatusBadRequest)

	fields := FieldErrors(err)
	if len(fields) != 1 || fields["Name"] == nil {
		t.Fatalf("expected only the neighboring validation failure, got %v", fields)
	}
}
