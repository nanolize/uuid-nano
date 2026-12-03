//go:build nanolize

package null_uuid_test

import (
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/google/uuid"
)

const sqlText = "12345678-abcd-1234-abcd-0123456789ab"

var sqlBytes = [16]byte{0x12, 0x34, 0x56, 0x78, 0xab, 0xcd, 0x12, 0x34, 0xab, 0xcd, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab}

func TestScanNilOnZeroValueLeavesNilAndInvalid(t *testing.T) {
	var nu uuid.NullUUID
	if err := nu.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) error = %v, want nil", err)
	}
	if nu.Valid {
		t.Errorf("Valid = true after Scan(nil), want false")
	}
	if nu.UUID != uuid.Nil {
		t.Errorf("UUID = %v after Scan(nil), want Nil", nu.UUID)
	}
}

func TestScanNilResetsAValidValue(t *testing.T) {
	nu := uuid.NullUUID{UUID: uuid.UUID(sqlBytes), Valid: true}
	if err := nu.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) error = %v, want nil", err)
	}
	if nu.Valid {
		t.Errorf("Valid = true after Scan(nil), want false")
	}
	if nu.UUID != uuid.Nil {
		t.Errorf("UUID = %v after Scan(nil), want the Nil UUID", nu.UUID)
	}
}

func TestScanStringSetsUUIDAndValid(t *testing.T) {
	var nu uuid.NullUUID
	if err := nu.Scan(sqlText); err != nil {
		t.Fatalf("Scan(%q) error = %v, want nil", sqlText, err)
	}
	if !nu.Valid {
		t.Errorf("Valid = false after a successful Scan, want true")
	}
	if nu.UUID != uuid.UUID(sqlBytes) {
		t.Errorf("UUID = %v, want %v", nu.UUID, uuid.UUID(sqlBytes))
	}
}

func TestScanAcceptsTheFormsUUIDScanAccepts(t *testing.T) {
	cases := []struct {
		name string
		src  interface{}
	}{
		{"upper case string", "12345678-ABCD-1234-ABCD-0123456789AB"},
		{"urn string", "urn:uuid:" + sqlText},
		{"braced string", "{" + sqlText + "}"},
		{"plain hex string", "12345678abcd1234abcd0123456789ab"},
		{"text bytes", []byte(sqlText)},
		{"raw 16 bytes", sqlBytes[:]},
	}
	for _, c := range cases {
		var nu uuid.NullUUID
		if err := nu.Scan(c.src); err != nil {
			t.Errorf("%s: Scan error = %v, want nil", c.name, err)
			continue
		}
		if !nu.Valid {
			t.Errorf("%s: Valid = false, want true", c.name)
		}
		if nu.UUID != uuid.UUID(sqlBytes) {
			t.Errorf("%s: UUID = %v, want %v", c.name, nu.UUID, uuid.UUID(sqlBytes))
		}
	}
}

func TestScanBadStringFailsWithUUIDScanError(t *testing.T) {
	var u uuid.UUID
	want := u.Scan("test")
	if want == nil {
		t.Fatalf("UUID.Scan(%q) succeeded, the case needs a failing input", "test")
	}

	nu := uuid.NullUUID{UUID: uuid.UUID(sqlBytes), Valid: true}
	err := nu.Scan("test")
	if err == nil {
		t.Fatalf("Scan(%q) error = nil, want an error", "test")
	}
	if err.Error() != want.Error() {
		t.Errorf("Scan(%q) error = %q, want UUID.Scan's %q", "test", err.Error(), want.Error())
	}
	if nu.Valid {
		t.Errorf("Valid = true after a failed Scan, want false")
	}
}

func TestScanUnsupportedTypeFails(t *testing.T) {
	var u uuid.UUID
	want := u.Scan(42)
	if want == nil {
		t.Fatalf("UUID.Scan(42) succeeded, the case needs a failing input")
	}

	nu := uuid.NullUUID{UUID: uuid.UUID(sqlBytes), Valid: true}
	err := nu.Scan(42)
	if err == nil {
		t.Fatalf("Scan(42) error = nil, want an error")
	}
	if err.Error() != want.Error() {
		t.Errorf("Scan(42) error = %q, want UUID.Scan's %q", err.Error(), want.Error())
	}
	if nu.Valid {
		t.Errorf("Valid = true after a failed Scan, want false")
	}
}

func TestScanMalformed36CharacterStringFails(t *testing.T) {
	const bad = "12345678-abcd-1234-abcd-0123456789ag"
	var u uuid.UUID
	want := u.Scan(bad)
	if want == nil {
		t.Fatalf("UUID.Scan(%q) succeeded, the case needs a failing input", bad)
	}

	var nu uuid.NullUUID
	err := nu.Scan(bad)
	if err == nil {
		t.Fatalf("Scan of a string with a non-hex digit: error = nil, want an error")
	}
	if err.Error() != want.Error() {
		t.Errorf("error = %q, want UUID.Scan's %q", err.Error(), want.Error())
	}
	if nu.Valid {
		t.Errorf("Valid = true after a failed Scan, want false")
	}
}

func TestScanSequenceValidThenFailureThenValidThenNil(t *testing.T) {
	var nu uuid.NullUUID

	if err := nu.Scan(sqlText); err != nil || !nu.Valid {
		t.Fatalf("first Scan: err = %v, Valid = %v, want nil and true", err, nu.Valid)
	}
	if err := nu.Scan("not-a-uuid"); err == nil {
		t.Fatalf("second Scan: error = nil, want an error")
	}
	if nu.Valid {
		t.Fatalf("second Scan: Valid = true after the failure, want false")
	}
	if v, err := nu.Value(); v != nil || err != nil {
		t.Errorf("Value after a failed Scan = (%v, %v), want (nil, nil)", v, err)
	}

	other := "00000000-0000-0000-0000-000000000001"
	if err := nu.Scan(other); err != nil {
		t.Fatalf("third Scan: error = %v, want nil", err)
	}
	if !nu.Valid || nu.UUID.String() != other {
		t.Errorf("third Scan: (%v, %v), want (%s, true)", nu.UUID, nu.Valid, other)
	}
	if v, err := nu.Value(); v != other || err != nil {
		t.Errorf("Value after the third Scan = (%v, %v), want (%q, nil)", v, err, other)
	}

	if err := nu.Scan(nil); err != nil {
		t.Fatalf("fourth Scan(nil): error = %v, want nil", err)
	}
	if nu.Valid || nu.UUID != uuid.Nil {
		t.Errorf("fourth Scan(nil): (%v, %v), want (Nil, false)", nu.UUID, nu.Valid)
	}
	if v, err := nu.Value(); v != nil || err != nil {
		t.Errorf("Value after Scan(nil) = (%v, %v), want (nil, nil)", v, err)
	}
}

func TestValueOfZeroValueIsNil(t *testing.T) {
	var nu uuid.NullUUID
	v, err := nu.Value()
	if err != nil {
		t.Errorf("Value error = %v, want nil", err)
	}
	if v != nil {
		t.Errorf("Value = %v, want nil", v)
	}
}

func TestValueIsNilWhenInvalidEvenWithUUIDSet(t *testing.T) {
	nu := uuid.NullUUID{UUID: uuid.UUID(sqlBytes), Valid: false}
	v, err := nu.Value()
	if err != nil {
		t.Errorf("Value error = %v, want nil", err)
	}
	if v != nil {
		t.Errorf("Value = %v, want nil for an invalid NullUUID", v)
	}
}

func TestValueOfValidIsTheUUIDValue(t *testing.T) {
	u := uuid.UUID(sqlBytes)
	want, wantErr := u.Value()
	if wantErr != nil {
		t.Fatalf("UUID.Value error = %v", wantErr)
	}

	nu := uuid.NullUUID{UUID: u, Valid: true}
	got, err := nu.Value()
	if err != nil {
		t.Fatalf("Value error = %v, want nil", err)
	}
	if got != want {
		t.Errorf("Value = %v, want the UUID's value %v", got, want)
	}
	if got != driver.Value(sqlText) {
		t.Errorf("Value = %#v, want the string %q", got, sqlText)
	}
}

func TestValueOfValidNilUUIDIsTheZeroText(t *testing.T) {
	nu := uuid.NullUUID{Valid: true}
	got, err := nu.Value()
	if err != nil {
		t.Fatalf("Value error = %v, want nil", err)
	}
	if got != driver.Value("00000000-0000-0000-0000-000000000000") {
		t.Errorf("Value = %#v, want the text of the Nil UUID", got)
	}
}

func TestUsableAsScannerAndValuer(t *testing.T) {
	var nu uuid.NullUUID
	var scanner sql.Scanner = &nu
	if err := scanner.Scan([]byte(sqlText)); err != nil {
		t.Fatalf("Scan through sql.Scanner: error = %v, want nil", err)
	}
	if !nu.Valid || nu.UUID != uuid.UUID(sqlBytes) {
		t.Fatalf("after Scan through sql.Scanner: (%v, %v), want (%s, true)", nu.UUID, nu.Valid, sqlText)
	}

	// A driver converts a query argument that is a Valuer through its Value.
	got, err := driver.DefaultParameterConverter.ConvertValue(nu)
	if err != nil {
		t.Fatalf("ConvertValue of a valid NullUUID: error = %v, want nil", err)
	}
	if got != driver.Value(sqlText) {
		t.Errorf("ConvertValue of a valid NullUUID = %#v, want %q", got, sqlText)
	}

	got, err = driver.DefaultParameterConverter.ConvertValue(uuid.NullUUID{})
	if err != nil {
		t.Fatalf("ConvertValue of an invalid NullUUID: error = %v, want nil", err)
	}
	if got != nil {
		t.Errorf("ConvertValue of an invalid NullUUID = %#v, want nil", got)
	}
}

func TestScanRoundTripsValue(t *testing.T) {
	src := uuid.NullUUID{UUID: uuid.UUID(sqlBytes), Valid: true}
	v, err := src.Value()
	if err != nil {
		t.Fatalf("Value error = %v", err)
	}
	var dst uuid.NullUUID
	if err := dst.Scan(v); err != nil {
		t.Fatalf("Scan(Value()) error = %v, want nil", err)
	}
	if dst != src {
		t.Errorf("Scan(Value()) = %+v, want %+v", dst, src)
	}

	// The value of an invalid one is nil, and scanning nil gives an invalid one.
	v, err = uuid.NullUUID{}.Value()
	if err != nil {
		t.Fatalf("Value error = %v", err)
	}
	dst = uuid.NullUUID{UUID: uuid.UUID(sqlBytes), Valid: true}
	if err := dst.Scan(v); err != nil {
		t.Fatalf("Scan(nil value) error = %v, want nil", err)
	}
	if dst != (uuid.NullUUID{}) {
		t.Errorf("Scan(nil value) = %+v, want the zero NullUUID", dst)
	}
}
