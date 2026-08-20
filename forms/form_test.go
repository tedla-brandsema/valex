package forms

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/tedla-brandsema/valex"
	_ "github.com/tedla-brandsema/valex/internal/stub" // registers stub directives
)

// formRequest builds an x-www-form-urlencoded POST carrying values.
func formRequest(values url.Values) *http.Request {
	return rawFormRequest(values.Encode())
}

// rawFormRequest builds an x-www-form-urlencoded POST with a raw body, for
// exercising malformed input.
func rawFormRequest(body string) *http.Request {
	req := httptest.NewRequest("POST", "/submit", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

// validateForm builds a form request from values, then binds and validates dst
// with a Validator, returning the validation error (nil if valid).
func validateForm(t *testing.T, values url.Values, dst any) error {
	t.Helper()
	v, err := New(formRequest(values))
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	return v.Validate(dst)
}

// wantStatus asserts that err is an *Error carrying the given HTTP status code.
func wantStatus(t *testing.T, err error, status int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with status %d, got nil", status)
	}
	var ferr *Error
	if !errors.As(err, &ferr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	if ferr.StatusCode() != status {
		t.Fatalf("expected status %d, got %d", status, ferr.StatusCode())
	}
}

func TestFormValidatorBindAndValidate(t *testing.T) {
	type Input struct {
		Name   string   `field:"name, max=1, required=true, default=unused" val:"minlen,size=3"`
		Age    int      `field:"age, max=1, required=true, default=0" val:"intrange,min=0,max=120"`
		Active bool     `field:"active, max=1, required=false, default=false"`
		Score  float64  `field:"score, max=1, required=false, default=0"`
		Tags   []string `field:"tags, max=2, required=false, default=unused"`
		Count  *int     `field:"count, max=1, required=false, default=0"`
	}

	values := url.Values{}
	values.Set("name", "Alice")
	values.Set("age", "30")
	values.Set("active", "true")
	values.Set("score", "1.5")
	values.Add("tags", "a")
	values.Add("tags", "b")
	values.Set("count", "7")

	var input Input
	if err := validateForm(t, values, &input); err != nil {
		t.Fatalf("expected validation to succeed, got %v", err)
	}

	if input.Name != "Alice" || input.Age != 30 || !input.Active || input.Score != 1.5 {
		t.Fatalf("unexpected bound values: %+v", input)
	}
	if len(input.Tags) != 2 || input.Tags[0] != "a" || input.Tags[1] != "b" {
		t.Fatalf("unexpected tags: %+v", input.Tags)
	}
	if input.Count == nil || *input.Count != 7 {
		t.Fatalf("unexpected count: %v", input.Count)
	}
}

func TestFormValidatorRequiredMissing(t *testing.T) {
	type Nested struct {
		Name string `field:"Name, max=1, required=true, default=unused"`
	}
	type Input struct {
		Nested Nested
	}

	var input Input
	err := validateForm(t, url.Values{}, &input)
	if err == nil {
		t.Fatal("expected required error")
	}
	if !strings.Contains(err.Error(), `form field "Nested.Name": field is required`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormValidatorDefaultValue(t *testing.T) {
	type Input struct {
		Mode string `field:"Mode, max=1, required=false, default=basic"`
	}

	var input Input
	if err := validateForm(t, url.Values{}, &input); err != nil {
		t.Fatalf("expected validation to succeed, got %v", err)
	}
	if input.Mode != "basic" {
		t.Fatalf("expected default value to be set, got %q", input.Mode)
	}
}

func TestFormValidatorConversionError(t *testing.T) {
	type Input struct {
		Count int `field:"count, max=1, required=false, default=0"`
	}

	values := url.Values{}
	values.Set("count", "nope")

	var input Input
	err := validateForm(t, values, &input)
	if err == nil {
		t.Fatal("expected conversion error")
	}
	if !strings.Contains(err.Error(), `form field "Count":`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormValidatorDefaultsRequiredFalse(t *testing.T) {
	type Input struct {
		Note string `field:"note"`
	}

	var input Input
	if err := validateForm(t, url.Values{}, &input); err != nil {
		t.Fatalf("expected validation to succeed, got %v", err)
	}
	if input.Note != "" {
		t.Fatalf("expected empty value when required/default omitted, got %q", input.Note)
	}
}

func TestFormValidatorDefaultsMaxOne(t *testing.T) {
	type Input struct {
		Tags []string `field:"tags"`
	}

	values := url.Values{}
	values.Add("tags", "a")
	values.Add("tags", "b")

	var input Input
	err := validateForm(t, values, &input)
	if err == nil {
		t.Fatal("expected max default error")
	}
	if !strings.Contains(err.Error(), "too many values") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormValidatorDefaultNonStringTypes(t *testing.T) {
	type Input struct {
		Count *int     `field:"count, default=9"`
		Rate  float64  `field:"rate, default=1.25"`
		Flag  bool     `field:"flag, default=true"`
		Note  string   `field:"note, default=hi"`
		Nums  []int    `field:"nums, max=3, default=5"`
		Flags []bool   `field:"flags, max=2, default=false"`
		Tags  []string `field:"tags, max=2, default=a"`
	}

	var input Input
	if err := validateForm(t, url.Values{}, &input); err != nil {
		t.Fatalf("expected validation to succeed, got %v", err)
	}
	if input.Count == nil || *input.Count != 9 {
		t.Fatalf("unexpected Count: %v", input.Count)
	}
	if input.Rate != 1.25 || !input.Flag || input.Note != "hi" {
		t.Fatalf("unexpected defaults: %+v", input)
	}
	if len(input.Nums) != 1 || input.Nums[0] != 5 {
		t.Fatalf("unexpected Nums: %+v", input.Nums)
	}
	if len(input.Flags) != 1 || input.Flags[0] != false {
		t.Fatalf("unexpected Flags: %+v", input.Flags)
	}
	if len(input.Tags) != 1 || input.Tags[0] != "a" {
		t.Fatalf("unexpected Tags: %+v", input.Tags)
	}
}

func TestFormValidatorRequiredEmptyValue(t *testing.T) {
	type Input struct {
		Name string `field:"name, required=true"`
	}

	values := url.Values{}
	values.Set("name", "")

	var input Input
	err := validateForm(t, values, &input)
	if err == nil {
		t.Fatal("expected required error")
	}
	if !strings.Contains(err.Error(), `form field "Name": field is required`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormValidatorMaxInvalid(t *testing.T) {
	type Input struct {
		Tags []string `field:"tags, max=zero"`
	}

	values := url.Values{}
	values.Add("tags", "a")

	var input Input
	err := validateForm(t, values, &input)
	var convErr *valex.ConversionError
	if !errors.As(err, &convErr) {
		t.Fatalf("expected conversion error, got %v", err)
	}
}

func TestFormValidatorPointerMissingOptional(t *testing.T) {
	type Input struct {
		Count *int `field:"count"`
	}

	var input Input
	if err := validateForm(t, url.Values{}, &input); err != nil {
		t.Fatalf("expected validation to succeed, got %v", err)
	}
	if input.Count != nil {
		t.Fatalf("expected nil Count when missing optional, got %v", input.Count)
	}
}

func TestFormValidatorSliceConversionError(t *testing.T) {
	type Input struct {
		Nums []int `field:"nums, max=3"`
	}

	values := url.Values{}
	values.Add("nums", "1")
	values.Add("nums", "x")

	var input Input
	err := validateForm(t, values, &input)
	if err == nil {
		t.Fatal("expected conversion error")
	}
	if !strings.Contains(err.Error(), `form field "Nums":`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormValidatorNestedErrorPath(t *testing.T) {
	type Inner struct {
		Code int `field:"code"`
	}
	type Outer struct {
		Inner Inner
	}

	values := url.Values{}
	values.Set("code", "bad")

	var input Outer
	err := validateForm(t, values, &input)
	if err == nil {
		t.Fatal("expected conversion error")
	}
	if !strings.Contains(err.Error(), `form field "Inner.Code":`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormValidatorUnsupportedKind(t *testing.T) {
	type Input struct {
		Meta map[string]string `field:"meta"`
	}

	values := url.Values{}
	values.Set("meta", "x")

	var input Input
	err := validateForm(t, values, &input)
	if err == nil {
		t.Fatal("expected unsupported type error")
	}
	if !strings.Contains(err.Error(), "unsupported field type") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBindFormValues(t *testing.T) {
	type Input struct {
		Name string `field:"name"`
		Age  int    `field:"age"`
	}

	values := url.Values{}
	values.Set("name", "Alice")
	values.Set("age", "29")

	var input Input
	if err := Bind(&input, values); err != nil {
		t.Fatalf("Bind error: %v", err)
	}
	if input.Name != "Alice" || input.Age != 29 {
		t.Fatalf("unexpected bound values: %+v", input)
	}
}

func TestValidateFormSuccess(t *testing.T) {
	type Input struct {
		Name string `field:"name" val:"minlen,size=3"`
	}

	values := url.Values{}
	values.Set("name", "Alice")

	var input Input
	if err := Validate(formRequest(values), &input); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestValidateFormStatusBadRequest(t *testing.T) {
	type Input struct {
		Tags []string `field:"tags, max=zero"`
	}

	values := url.Values{}
	values.Add("tags", "a")

	var input Input
	wantStatus(t, Validate(formRequest(values), &input), http.StatusBadRequest)
}

func TestValidateFormStatusMissingRequired(t *testing.T) {
	type Input struct {
		Name string `field:"name, required=true"`
	}

	var input Input
	wantStatus(t, Validate(formRequest(url.Values{}), &input), http.StatusUnprocessableEntity)
}

func TestValidateFormStatusUnprocessable(t *testing.T) {
	type Input struct {
		Name string `field:"name" val:"minlen,size=3"`
	}

	values := url.Values{}
	values.Set("name", "Al")

	var input Input
	wantStatus(t, Validate(formRequest(values), &input), http.StatusUnprocessableEntity)
}

func TestValidateFormParseError(t *testing.T) {
	type Input struct {
		Name string `field:"name"`
	}

	var input Input
	wantStatus(t, Validate(rawFormRequest("name=%zz"), &input), http.StatusBadRequest)
}

// The (*Validator).Validate method wraps failures in *Error too, not only the
// package-level Validate convenience wrapper.
func TestFormValidatorMethodWrapsError(t *testing.T) {
	type Input struct {
		Name string `field:"name" val:"minlen,size=3"`
	}

	values := url.Values{}
	values.Set("name", "Al") // shorter than min length 3

	var input Input
	wantStatus(t, validateForm(t, values, &input), http.StatusUnprocessableEntity)
}

// Unsigned fields are a supported kind in setValueFromRaw but nothing else in
// the suite binds one, so both the success and the parse-failure path here are
// otherwise dead. A negative value is the interesting failure: ParseUint must
// reject the sign and return a field-scoped 422 rather than panic.
func TestFormValidatorUintField(t *testing.T) {
	type Input struct {
		Count uint32 `field:"count"`
	}

	t.Run("binds", func(t *testing.T) {
		values := url.Values{}
		values.Set("count", "42")

		var input Input
		if err := validateForm(t, values, &input); err != nil {
			t.Fatalf("expected uint to bind, got %v", err)
		}
		if input.Count != 42 {
			t.Fatalf("expected Count 42, got %d", input.Count)
		}
	})

	t.Run("rejects negative", func(t *testing.T) {
		values := url.Values{}
		values.Set("count", "-1")

		var input Input
		err := validateForm(t, values, &input)
		wantStatus(t, err, http.StatusUnprocessableEntity)
		if !strings.Contains(err.Error(), `form field "Count":`) {
			t.Fatalf("expected a field-scoped bind error, got %v", err)
		}
	})
}

// The int conversion failure is covered above; bool and float are the same shape
// and equally reachable from a request, so an unparsable value for either must
// also come back as a field-scoped 422 rather than a 400 or a panic.
func TestFormValidatorBoolAndFloatConversionErrors(t *testing.T) {
	type Input struct {
		Active bool    `field:"active"`
		Score  float64 `field:"score"`
	}

	for _, tc := range []struct {
		key, value, field string
	}{
		{"active", "maybe", "Active"},
		{"score", "high", "Score"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			values := url.Values{}
			values.Set(tc.key, tc.value)

			var input Input
			err := validateForm(t, values, &input)
			wantStatus(t, err, http.StatusUnprocessableEntity)
			if !strings.Contains(err.Error(), `form field "`+tc.field+`":`) {
				t.Fatalf("expected a bind error keyed to %s, got %v", tc.field, err)
			}
		})
	}
}

// A malformed "field" tag is a developer mistake, not bad input, so it is 400
// and carries no field key — the same distinction bindField documents.
func TestFormValidatorMalformedFieldTag(t *testing.T) {
	tests := []struct {
		name string
		dst  any
	}{
		{"option without =", &struct {
			Name string `field:"name, max"`
		}{}},
		{"empty option key", &struct {
			Name string `field:"name, =1"`
		}{}},
		{"empty option value", &struct {
			Name string `field:"name, max="`
		}{}},
	}

	values := url.Values{}
	values.Set("name", "Alice")

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateForm(t, values, tc.dst)
			wantStatus(t, err, http.StatusBadRequest)
			if got := FieldErrors(err); got != nil {
				t.Fatalf("a malformed tag should key to no field, got %v", got)
			}
		})
	}
}

// An empty positional key defaults to the Go field name, as documented. This
// supports both the bare field:"" form and options without a repeated key,
// analogous to encoding/json's json:",omitempty" convention.
func TestFormValidatorDefaultsToStructFieldName(t *testing.T) {
	t.Run("empty tag", func(t *testing.T) {
		dst := &struct {
			Name string `field:""`
		}{}
		if err := validateForm(t, url.Values{"Name": {"Alice"}}, dst); err != nil {
			t.Fatalf("expected empty key to use field name, got %v", err)
		}
		if dst.Name != "Alice" {
			t.Fatalf("expected Name to bind from field-name key, got %q", dst.Name)
		}
	})

	t.Run("options only", func(t *testing.T) {
		dst := &struct {
			Name []string `field:",max=2"`
		}{}
		values := url.Values{"Name": {"Alice", "Bob"}}
		if err := validateForm(t, values, dst); err != nil {
			t.Fatalf("expected options-only tag to use field name, got %v", err)
		}
		if len(dst.Name) != 2 || dst.Name[0] != "Alice" || dst.Name[1] != "Bob" {
			t.Fatalf("expected both Name values to bind, got %v", dst.Name)
		}
	})
}

// max=0 is invalid trusted tag configuration, so it is a field-less 400 whether
// or not the request contains a value. It must not be misclassified as bad user
// input merely because enforceMax happens during binding.
func TestFormValidatorMaxZero(t *testing.T) {
	type Input struct {
		Tags []string `field:"tags, max=0"`
	}

	for _, tc := range []struct {
		name   string
		values url.Values
	}{
		{"field present", url.Values{"tags": []string{"a"}}},
		{"field missing", url.Values{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var input Input
			err := validateForm(t, tc.values, &input)
			wantStatus(t, err, http.StatusBadRequest)
			if !strings.Contains(err.Error(), "invalid max 0") {
				t.Fatalf("expected the invalid-max error, got %v", err)
			}
			if got := FieldErrors(err); got != nil {
				t.Fatalf("invalid tag configuration should key to no field, got %v", got)
			}
		})
	}
}

// A default that cannot convert to the field type is a developer error in the
// tag, surfacing when the request omits the value.
func TestFormValidatorDefaultConversionError(t *testing.T) {
	type Input struct {
		Count int `field:"count, default=nope"`
	}

	var input Input
	err := validateForm(t, url.Values{}, &input)
	wantStatus(t, err, http.StatusBadRequest)
	if !strings.Contains(err.Error(), `form field "Count" configuration: invalid default`) {
		t.Fatalf("expected the configuration error to identify Count, got %v", err)
	}
	if got := FieldErrors(err); got != nil {
		t.Fatalf("invalid tag configuration should key to no field, got %v", got)
	}
}

// Bind is the non-HTTP entry point and does its own target check, returning a
// plain error rather than an *Error with a status.
func TestBindRejectsNonPointer(t *testing.T) {
	type Input struct {
		Name string `field:"name"`
	}

	err := Bind(Input{}, url.Values{})
	if err == nil {
		t.Fatal("expected an error binding into a non-pointer")
	}
	if !strings.Contains(err.Error(), "expected a pointer to a struct") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// bindStructFields recurses into pointer fields, but only when they point at a
// struct. A non-nil pointer to a non-struct is skipped rather than treated as
// one to walk.
func TestFormValidatorPointerToNonStruct(t *testing.T) {
	count := 7
	input := struct {
		Count *int
		Name  string `field:"name"`
	}{Count: &count}

	values := url.Values{}
	values.Set("name", "Alice")

	if err := validateForm(t, values, &input); err != nil {
		t.Fatalf("expected the non-struct pointer to be skipped, got %v", err)
	}
	if input.Name != "Alice" {
		t.Fatalf("expected Name to bind, got %q", input.Name)
	}
	if *input.Count != 7 {
		t.Fatalf("expected Count untouched, got %d", *input.Count)
	}
}

// bindStructFields walks into a non-nil pointer to a struct, so a nested
// *Address binds like an embedded one and its error path keeps the outer field
// in the path.
func TestFormValidatorPointerToNestedStruct(t *testing.T) {
	type Address struct {
		City string `field:"city" val:"minlen,size=2"`
	}
	type Input struct {
		Name string `field:"name"`
		Addr *Address
	}

	t.Run("binds through the pointer", func(t *testing.T) {
		values := url.Values{}
		values.Set("name", "Alice")
		values.Set("city", "Utrecht")

		input := Input{Addr: &Address{}}
		if err := validateForm(t, values, &input); err != nil {
			t.Fatalf("expected nested pointer struct to bind, got %v", err)
		}
		if input.Addr.City != "Utrecht" {
			t.Fatalf("expected City to bind, got %q", input.Addr.City)
		}
	})

	t.Run("reports the nested field path", func(t *testing.T) {
		values := url.Values{}
		values.Set("name", "Alice")
		values.Set("city", "1") // too short for minlen

		input := Input{Addr: &Address{}}
		err := validateForm(t, values, &input)
		wantStatus(t, err, http.StatusUnprocessableEntity)
		if !strings.Contains(err.Error(), "Addr.City") {
			t.Fatalf("expected the error to name Addr.City, got %v", err)
		}
	})
}

// Stray separators in a field tag are skipped rather than reported, matching how
// the val tag tolerates a doubled or trailing ";".
func TestFormValidatorFieldTagStraySeparators(t *testing.T) {
	type Input struct {
		Tags []string `field:"tags,,max=2,"`
	}

	values := url.Values{}
	values.Add("tags", "a")
	values.Add("tags", "b")

	var input Input
	if err := validateForm(t, values, &input); err != nil {
		t.Fatalf("expected stray commas to be ignored, got %v", err)
	}
	if len(input.Tags) != 2 {
		t.Fatalf("expected 2 tags, got %v", input.Tags)
	}
}

// ValidateAll returns nil — not an empty envelope — when nothing fails, which is
// the path every caller hits on a good request.
func TestValidateAllSuccess(t *testing.T) {
	type Signup struct {
		Name string `field:"name" val:"minlen,size=3"`
		Age  int    `field:"age" val:"intrange,min=1,max=150"`
	}

	values := url.Values{}
	values.Set("name", "Alice")
	values.Set("age", "29")

	var in Signup
	if err := ValidateAll(formRequest(values), &in); err != nil {
		t.Fatalf("expected a valid form to pass, got %v", err)
	}
	if in.Name != "Alice" || in.Age != 29 {
		t.Fatalf("unexpected bound values: %+v", in)
	}
}

// A binding failure inside a nested pointer struct must propagate out of the
// recursion in stop-at-first mode. The validation-failure case above does not
// reach this path, because binding succeeds there and the val tag fails later.
func TestFormValidatorPointerToNestedStructBindError(t *testing.T) {
	type Address struct {
		Number int `field:"number"`
	}
	type Input struct {
		Addr *Address
	}

	values := url.Values{}
	values.Set("number", "not-a-number")

	input := Input{Addr: &Address{}}
	err := validateForm(t, values, &input)
	wantStatus(t, err, http.StatusUnprocessableEntity)
	if !strings.Contains(err.Error(), `form field "Addr.Number":`) {
		t.Fatalf("expected the bind error to carry the nested path, got %v", err)
	}
}
