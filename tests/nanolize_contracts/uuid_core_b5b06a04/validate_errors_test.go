//go:build nanolize

package uuid_core_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

const veCanon = "f47ac10b-58cc-4372-8567-0e02b2c3d479"

func TestValidateAcceptsTheFourForms(t *testing.T) {
	for _, in := range []string{
		veCanon,
		"F47AC10B-58CC-4372-8567-0E02B2C3D479",
		"00000000-0000-0000-0000-000000000000",
		"urn:uuid:" + veCanon,
		"URN:UUID:" + veCanon,
		"uRn:UuId:" + veCanon,
		"{" + veCanon + "}",
		"{F47AC10B-58CC-4372-8567-0E02B2C3D479}",
		"f47ac10b58cc437285670e02b2c3d479",
		"F47AC10B58CC437285670E02B2C3D479",
	} {
		if err := uuid.Validate(in); err != nil {
			t.Errorf("Validate(%q) = %v, want nil", in, err)
		}
	}
}

func TestValidateBracedFormChecksBothBraces(t *testing.T) {
	for _, in := range []string{
		"(" + veCanon + ")",
		"{" + veCanon + ")",
		"(" + veCanon + "}",
		"}" + veCanon + "{",
		"[" + veCanon + "]",
		" " + veCanon + " ",
		"{" + veCanon + "{",
		"x" + veCanon + "}",
		// The braces are looked at before the body.
		"(g47ac10b-58cc-4372-8567-0e02b2c3d479)",
	} {
		if len(in) != 38 {
			t.Fatalf("test input %q has %d bytes, want 38", in, len(in))
		}
		err := uuid.Validate(in)
		if err == nil {
			t.Errorf("Validate(%q) = nil, want an error", in)
			continue
		}
		if !errors.Is(err, uuid.ErrInvalidBracketedFormat) {
			t.Errorf("Validate(%q) = %v, want ErrInvalidBracketedFormat", in, err)
		}
		if err.Error() != "invalid bracketed UUID format" {
			t.Errorf("Validate(%q) message %q", in, err.Error())
		}
	}
	// Parse does not look at the two outer bytes, Validate does.
	loose := "(" + veCanon + ")"
	if _, err := uuid.Parse(loose); err != nil {
		t.Errorf("Parse(%q) error %v, want nil", loose, err)
	}
	// Right braces around a wrong body are a format error, not a bracket error.
	for _, in := range []string{
		"{g47ac10b-58cc-4372-8567-0e02b2c3d479}",
		"{f47ac10b558cc-4372-8567-0e02b2c3d479}",
		"{f47ac10b-58cc-4372-8567-0e02b2c3d47 }",
	} {
		err := uuid.Validate(in)
		if !errors.Is(err, uuid.ErrInvalidUUIDFormat) {
			t.Errorf("Validate(%q) = %v, want ErrInvalidUUIDFormat", in, err)
		}
		if errors.Is(err, uuid.ErrInvalidBracketedFormat) {
			t.Errorf("Validate(%q) = %v, must not be ErrInvalidBracketedFormat", in, err)
		}
	}
}

func TestValidateRejectsBadBodies(t *testing.T) {
	for _, in := range []string{
		"f47ac10b158cc-4372-8567-0e02b2c3d479",
		"f47ac10b-58cc24372-8567-0e02b2c3d479",
		"f47ac10b-58cc-437238567-0e02b2c3d479",
		"f47ac10b-58cc-4372-856740e02b2c3d479",
		"g47ac10b-58cc-4372-8567-0e02b2c3d479",
		"f47ac10b-58cc-4372-8567-0e02b2c3d47g",
		"urn:uuid:f47ac10b-58cc-4372-8567-0e02b2c3d47g",
		"urn:uuid:f47ac10b-58cc-4372185670-e02b2c3d479",
		"g47ac10b58cc437285670e02b2c3d479",
		"f47ac10b58cc437285670e02b2c3d47g",
		"f47ac10b-58cc437285670e02b2c3d47",
	} {
		err := uuid.Validate(in)
		if err == nil {
			t.Errorf("Validate(%q) = nil, want an error", in)
			continue
		}
		if !errors.Is(err, uuid.ErrInvalidUUIDFormat) {
			t.Errorf("Validate(%q) = %v, want ErrInvalidUUIDFormat", in, err)
		}
		if err.Error() != "invalid UUID format" {
			t.Errorf("Validate(%q) message %q", in, err.Error())
		}
	}
}

func TestValidateRejectsOtherPrefixAndOtherLengths(t *testing.T) {
	err := uuid.Validate("urn:uuix:" + veCanon)
	if err == nil || err.Error() != `invalid urn prefix: "urn:uuix:"` {
		t.Errorf("Validate(wrong prefix) = %v", err)
	}
	if !errors.Is(err, uuid.ErrInvalidURNPrefix) {
		t.Errorf("Validate(wrong prefix) = %v, want a URNPrefixError", err)
	}
	const long = "urn:uuid:f47ac10b-58cc-4372-8567-0e02b2c3d479-0123456789"
	seen := 0
	for n := 0; n <= len(long); n++ {
		if n == 32 || n == 36 || n == 38 || n == 45 {
			continue
		}
		err := uuid.Validate(long[:n])
		want := fmt.Sprintf("invalid UUID length: %d", n)
		if err == nil || err.Error() != want {
			t.Errorf("Validate(%d bytes) = %v, want %q", n, err, want)
			continue
		}
		if !uuid.IsInvalidLengthError(err) {
			t.Errorf("IsInvalidLengthError(Validate(%d bytes)) = false", n)
		}
		seen++
	}
	if seen != len(long)+1-4 {
		t.Errorf("%d lengths were rejected as wanted, want %d", seen, len(long)+1-4)
	}
}

func TestParseErrorsAreTheExportedValues(t *testing.T) {
	_, err := uuid.Parse("g47ac10b-58cc-4372-8567-0e02b2c3d479")
	if !errors.Is(err, uuid.ErrInvalidUUIDFormat) {
		t.Errorf("Parse(bad digit) = %v, want ErrInvalidUUIDFormat", err)
	}
	if errors.Is(err, uuid.ErrInvalidBracketedFormat) || errors.Is(err, uuid.ErrInvalidURNPrefix) || uuid.IsInvalidLengthError(err) {
		t.Errorf("Parse(bad digit) = %v matches another error", err)
	}
	_, err = uuid.ParseBytes([]byte("g47ac10b58cc437285670e02b2c3d479"))
	if !errors.Is(err, uuid.ErrInvalidUUIDFormat) {
		t.Errorf("ParseBytes(bad raw hex) = %v, want ErrInvalidUUIDFormat", err)
	}
	if got := uuid.ErrInvalidUUIDFormat.Error(); got != "invalid UUID format" {
		t.Errorf("ErrInvalidUUIDFormat reads %q", got)
	}
	if got := uuid.ErrInvalidBracketedFormat.Error(); got != "invalid bracketed UUID format" {
		t.Errorf("ErrInvalidBracketedFormat reads %q", got)
	}
	if errors.Is(uuid.ErrInvalidUUIDFormat, uuid.ErrInvalidBracketedFormat) {
		t.Errorf("ErrInvalidUUIDFormat matches ErrInvalidBracketedFormat")
	}
}

func TestURNPrefixErrorMatchesAnyURNPrefixError(t *testing.T) {
	_, err := uuid.Parse("urn:uuix:" + veCanon)
	if err == nil {
		t.Fatalf("Parse(wrong prefix) succeeded")
	}
	if err.Error() != `invalid urn prefix: "urn:uuix:"` {
		t.Errorf("message %q", err.Error())
	}
	if !errors.Is(err, uuid.ErrInvalidURNPrefix) {
		t.Errorf("errors.Is(err, ErrInvalidURNPrefix) = false")
	}
	if !errors.Is(err, uuid.URNPrefixError{}) {
		t.Errorf("errors.Is(err, URNPrefixError{}) = false")
	}
	var target uuid.URNPrefixError
	if !errors.As(err, &target) {
		t.Fatalf("errors.As(err, *URNPrefixError) = false")
	}
	if target.Error() != `invalid urn prefix: "urn:uuix:"` {
		t.Errorf("errors.As target reads %q", target.Error())
	}
	_, other := uuid.ParseBytes([]byte("URN+UUID+" + veCanon))
	if other == nil || other.Error() != `invalid urn prefix: "URN+UUID+"` {
		t.Fatalf("ParseBytes(other prefix) = %v", other)
	}
	// Errors with different prefixes match each other through Is.
	if !errors.Is(err, other) || !errors.Is(other, err) {
		t.Errorf("two URNPrefixErrors with different prefixes do not match")
	}
	if !target.Is(other) || !target.Is(uuid.ErrInvalidURNPrefix) {
		t.Errorf("URNPrefixError.Is(URNPrefixError) = false")
	}
	if target.Is(uuid.ErrInvalidUUIDFormat) || target.Is(uuid.ErrInvalidLength) || target.Is(errors.New("x")) {
		t.Errorf("URNPrefixError.Is matches an error of another type")
	}
	if errors.Is(err, uuid.ErrInvalidUUIDFormat) || uuid.IsInvalidLengthError(err) {
		t.Errorf("a URNPrefixError matches another exported error")
	}
	// A wrapped one is still found.
	wrapped := fmt.Errorf("reading id: %w", err)
	if !errors.Is(wrapped, uuid.ErrInvalidURNPrefix) {
		t.Errorf("a wrapped URNPrefixError is not matched")
	}
	// The exported value is the zero value: no prefix.
	var zero uuid.URNPrefixError
	if uuid.ErrInvalidURNPrefix != zero {
		t.Errorf("ErrInvalidURNPrefix is not the zero URNPrefixError")
	}
	if got := uuid.ErrInvalidURNPrefix.Error(); got != `invalid urn prefix: ""` {
		t.Errorf("ErrInvalidURNPrefix reads %q", got)
	}
	// The prefix is quoted as Go quotes a string.
	_, quoted := uuid.Parse("urn:\"uid\"" + veCanon)
	if quoted == nil || quoted.Error() != `invalid urn prefix: "urn:\"uid\""` {
		t.Errorf("Parse(prefix with quotes) = %v", quoted)
	}
}

func TestInvalidLengthErrorAndItsMatcher(t *testing.T) {
	_, err := uuid.Parse("abc")
	if err == nil || err.Error() != "invalid UUID length: 3" {
		t.Fatalf("Parse(abc) = %v", err)
	}
	if !errors.Is(err, uuid.ErrInvalidLength) {
		t.Errorf("errors.Is(err, ErrInvalidLength) = false")
	}
	if !uuid.IsInvalidLengthError(err) {
		t.Errorf("IsInvalidLengthError(err) = false")
	}
	if !uuid.IsInvalidLengthError(fmt.Errorf("reading id: %w", err)) {
		t.Errorf("IsInvalidLengthError(wrapped) = false")
	}
	if !uuid.IsInvalidLengthError(uuid.ErrInvalidLength) {
		t.Errorf("IsInvalidLengthError(ErrInvalidLength) = false")
	}
	_, bytesErr := uuid.ParseBytes([]byte("abcd"))
	if !uuid.IsInvalidLengthError(bytesErr) || bytesErr.Error() != "invalid UUID length: 4" {
		t.Errorf("ParseBytes(abcd) = %v", bytesErr)
	}
	for _, e := range []error{
		nil,
		uuid.ErrInvalidUUIDFormat,
		uuid.ErrInvalidBracketedFormat,
		uuid.ErrInvalidURNPrefix,
		errors.New("invalid UUID length: 3"),
	} {
		if uuid.IsInvalidLengthError(e) {
			t.Errorf("IsInvalidLengthError(%v) = true", e)
		}
	}
	_, formatErr := uuid.Parse("g47ac10b-58cc-4372-8567-0e02b2c3d479")
	if uuid.IsInvalidLengthError(formatErr) {
		t.Errorf("IsInvalidLengthError(format error) = true")
	}
	// ErrInvalidLength is the zero value: the error of an empty input.
	if got := uuid.ErrInvalidLength.Error(); got != "invalid UUID length: 0" {
		t.Errorf("ErrInvalidLength reads %q", got)
	}
	_, empty := uuid.Parse("")
	if empty != error(uuid.ErrInvalidLength) {
		t.Errorf("Parse(\"\") = %v, want a value equal to ErrInvalidLength", empty)
	}
	if err == error(uuid.ErrInvalidLength) {
		t.Errorf("the error of a 3 byte input equals ErrInvalidLength")
	}
}
