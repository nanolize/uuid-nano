//go:build nanolize

package randomv4

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"
)

// pattern returns n bytes, the i-th being byte(i % 251), so that the 16
// bytes at one offset differ from the 16 bytes at any other offset used.
func pattern(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i % 251)
	}
	return b
}

// v4Of is what RFC 4122 makes of 16 random bytes: the version nibble of
// byte 6 becomes 4, the two top bits of byte 8 become 10.
func v4Of(b []byte) uuid.UUID {
	var u uuid.UUID
	copy(u[:], b)
	u[6] = (u[6] & 0x0f) | 0x40
	u[8] = (u[8] & 0x3f) | 0x80
	return u
}

// source is a package random source of the test's own: it hands out its
// bytes in order, counts those it gave, and at its end fails with err
// (io.EOF when err is nil).
type source struct {
	data  []byte
	given int
	err   error
}

func (s *source) Read(p []byte) (int, error) {
	if s.given == len(s.data) {
		if s.err != nil {
			return 0, s.err
		}
		return 0, io.EOF
	}
	n := copy(p, s.data[s.given:])
	s.given += n
	return n, nil
}

// restore puts the package back to its default source with the pool off.
func restore() {
	uuid.DisableRandPool()
	uuid.SetRand(nil)
}

// panicOf runs f and returns what it panicked with, nil when it returned.
func panicOf(f func()) (value interface{}) {
	defer func() { value = recover() }()
	f()
	return nil
}

func TestNewRandomDefaultSourceIsVersion4(t *testing.T) {
	defer restore()
	for i := 0; i < 40; i++ {
		// The pool is switched on for the second half: 20 UUIDs cross a refill.
		if i == 20 {
			uuid.EnableRandPool()
		}
		u, err := uuid.NewRandom()
		if err != nil {
			t.Fatalf("call %d: unexpected error %v", i, err)
		}
		if u.Version() != uuid.Version(4) {
			t.Errorf("call %d: Version() = %d, want 4", i, u.Version())
		}
		if u.Variant() != uuid.RFC4122 {
			t.Errorf("call %d: Variant() = %v, want RFC4122", i, u.Variant())
		}
		if u[6]&0xf0 != 0x40 || u[8]&0xc0 != 0x80 {
			t.Errorf("call %d: bytes 6 and 8 are %#02x and %#02x", i, u[6], u[8])
		}
	}
}

func TestNewAndNewStringDefaultSource(t *testing.T) {
	defer restore()
	u := uuid.New()
	if u.Version() != uuid.Version(4) || u.Variant() != uuid.RFC4122 {
		t.Errorf("New() = %v: version %d, variant %v", u, u.Version(), u.Variant())
	}
	s := uuid.NewString()
	if len(s) != 36 {
		t.Fatalf("NewString() = %q, length %d, want 36", s, len(s))
	}
	if s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		t.Errorf("NewString() = %q, want hyphens at 8, 13, 18 and 23", s)
	}
	if s[14] != '4' {
		t.Errorf("NewString() = %q, want version digit 4 at index 14", s)
	}
	if c := s[19]; c != '8' && c != '9' && c != 'a' && c != 'b' {
		t.Errorf("NewString() = %q, want variant digit 8, 9, a or b at index 19", s)
	}
	parsed, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("Parse(NewString()) failed: %v", err)
	}
	if parsed.String() != s {
		t.Errorf("NewString() = %q is not the canonical form %q", s, parsed.String())
	}
}

func TestNewRandomReadsSixteenBytesFromSetRand(t *testing.T) {
	defer restore()
	src := &source{data: pattern(48)}
	uuid.SetRand(src)

	want := []string{
		"00010203-0405-4607-8809-0a0b0c0d0e0f",
		"10111213-1415-4617-9819-1a1b1c1d1e1f",
		"20212223-2425-4627-a829-2a2b2c2d2e2f",
	}
	for i, w := range want {
		u, err := uuid.NewRandom()
		if err != nil {
			t.Fatalf("call %d: unexpected error %v", i, err)
		}
		if u.String() != w {
			t.Errorf("call %d: got %q, want %q", i, u.String(), w)
		}
		if u != v4Of(src.data[16*i:16*i+16]) {
			t.Errorf("call %d: got %v, not the source's bytes %d..%d", i, u, 16*i, 16*i+15)
		}
		if src.given != 16*(i+1) {
			t.Errorf("call %d: the source gave %d bytes, want %d", i, src.given, 16*(i+1))
		}
	}

	// The source is exhausted.
	u, err := uuid.NewRandom()
	if !errors.Is(err, io.EOF) {
		t.Errorf("exhausted source: err = %v, want io.EOF", err)
	}
	if u != uuid.Nil {
		t.Errorf("exhausted source: got %v, want the Nil UUID", u)
	}
}

func TestNewRandomShortSource(t *testing.T) {
	defer restore()
	uuid.SetRand(bytes.NewReader(pattern(15)))
	u, err := uuid.NewRandom()
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("15 byte source: err = %v, want io.ErrUnexpectedEOF", err)
	}
	if u != uuid.Nil {
		t.Errorf("15 byte source: got %v, want the Nil UUID", u)
	}
}

func TestNewAndNewStringFromSetRand(t *testing.T) {
	defer restore()
	uuid.SetRand(bytes.NewReader(pattern(48)))

	if u := uuid.New(); u.String() != "00010203-0405-4607-8809-0a0b0c0d0e0f" {
		t.Errorf("New() = %q", u.String())
	}
	if s := uuid.NewString(); s != "10111213-1415-4617-9819-1a1b1c1d1e1f" {
		t.Errorf("NewString() = %q", s)
	}
	u, err := uuid.NewRandom()
	if err != nil {
		t.Fatalf("NewRandom: unexpected error %v", err)
	}
	if u.String() != "20212223-2425-4627-a829-2a2b2c2d2e2f" {
		t.Errorf("NewRandom() = %q", u.String())
	}
}

func TestSetRandNilRestoresWorkingSource(t *testing.T) {
	defer restore()
	uuid.SetRand(bytes.NewReader(nil))
	u, err := uuid.NewRandom()
	if !errors.Is(err, io.EOF) || u != uuid.Nil {
		t.Fatalf("empty source: got %v, %v, want Nil and io.EOF", u, err)
	}

	uuid.SetRand(nil)
	u, err = uuid.NewRandom()
	if err != nil {
		t.Fatalf("after SetRand(nil): unexpected error %v", err)
	}
	if u.Version() != uuid.Version(4) || u.Variant() != uuid.RFC4122 {
		t.Errorf("after SetRand(nil): got %v, version %d, variant %v", u, u.Version(), u.Variant())
	}
}

func TestNewPanicsWithTheSourceError(t *testing.T) {
	defer restore()
	boom := errors.New("boom: no entropy")
	uuid.SetRand(&source{err: boom})

	v := panicOf(func() { uuid.New() })
	err, ok := v.(error)
	if !ok {
		t.Fatalf("New() panicked with %#v, want an error", v)
	}
	if !errors.Is(err, boom) {
		t.Errorf("New() panicked with %v, want %v", err, boom)
	}
	if err.Error() != "boom: no entropy" {
		t.Errorf("New() panicked with message %q", err.Error())
	}

	v = panicOf(func() { uuid.NewString() })
	err, ok = v.(error)
	if !ok {
		t.Fatalf("NewString() panicked with %#v, want an error", v)
	}
	if !errors.Is(err, boom) {
		t.Errorf("NewString() panicked with %v, want %v", err, boom)
	}

	// NewRandom reports the same failure without a panic.
	u, rerr := uuid.NewRandom()
	if !errors.Is(rerr, boom) || u != uuid.Nil {
		t.Errorf("NewRandom() = %v, %v, want Nil and %v", u, rerr, boom)
	}
}

func TestNewPanicsOnShortSource(t *testing.T) {
	defer restore()
	uuid.SetRand(bytes.NewReader(pattern(7)))
	v := panicOf(func() { uuid.New() })
	err, ok := v.(error)
	if !ok {
		t.Fatalf("New() panicked with %#v, want an error", v)
	}
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("New() panicked with %v, want io.ErrUnexpectedEOF", err)
	}

	// The seven bytes are gone: the source is empty now.
	v = panicOf(func() { uuid.NewString() })
	err, ok = v.(error)
	if !ok {
		t.Fatalf("NewString() panicked with %#v, want an error", v)
	}
	if !errors.Is(err, io.EOF) {
		t.Errorf("NewString() panicked with %v, want io.EOF", err)
	}
}

func TestPoolServesSixteenUUIDsPerRefill(t *testing.T) {
	defer restore()
	src := &source{data: pattern(600)}
	uuid.SetRand(src)
	uuid.EnableRandPool()

	// 32 UUIDs: two refills of 256 bytes, sixteen UUIDs from each.
	for i := 0; i < 32; i++ {
		u, err := uuid.NewRandom()
		if err != nil {
			t.Fatalf("call %d: unexpected error %v", i, err)
		}
		if want := v4Of(src.data[16*i : 16*i+16]); u != want {
			t.Errorf("call %d: got %v, want %v", i, u, want)
		}
		wantGiven := 256
		if i >= 16 {
			wantGiven = 512
		}
		if src.given != wantGiven {
			t.Errorf("call %d: the source gave %d bytes, want %d", i, src.given, wantGiven)
		}
	}

	// 88 bytes are left in the source: the third refill fails.
	u, err := uuid.NewRandom()
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("failed refill: err = %v, want io.ErrUnexpectedEOF", err)
	}
	if u != uuid.Nil {
		t.Errorf("failed refill: got %v, want the Nil UUID", u)
	}
}

func TestPoolPinnedValues(t *testing.T) {
	defer restore()
	uuid.SetRand(bytes.NewReader(pattern(256)))
	uuid.EnableRandPool()

	if u := uuid.New(); u.String() != "00010203-0405-4607-8809-0a0b0c0d0e0f" {
		t.Errorf("first pooled New() = %q", u.String())
	}
	if s := uuid.NewString(); s != "10111213-1415-4617-9819-1a1b1c1d1e1f" {
		t.Errorf("second pooled NewString() = %q", s)
	}
	var last uuid.UUID
	for i := 2; i < 16; i++ {
		u, err := uuid.NewRandom()
		if err != nil {
			t.Fatalf("pooled call %d: unexpected error %v", i, err)
		}
		last = u
	}
	// Bytes 240..255 of the pool; 251..255 hold 0..4 in the pattern.
	if last.String() != "f0f1f2f3-f4f5-46f7-b8f9-fa0001020304" {
		t.Errorf("sixteenth pooled UUID = %q", last.String())
	}
	// The pool is empty and so is the source.
	u, err := uuid.NewRandom()
	if !errors.Is(err, io.EOF) || u != uuid.Nil {
		t.Errorf("seventeenth pooled call = %v, %v, want Nil and io.EOF", u, err)
	}
}

func TestPoolFailedRefillThenGoodSource(t *testing.T) {
	defer restore()
	uuid.EnableRandPool()

	// Sixteen bytes do not fill a pool of 256.
	uuid.SetRand(bytes.NewReader(pattern(16)))
	u, err := uuid.NewRandom()
	if !errors.Is(err, io.ErrUnexpectedEOF) || u != uuid.Nil {
		t.Errorf("16 byte source: got %v, %v, want Nil and io.ErrUnexpectedEOF", u, err)
	}

	// 255 bytes do not either.
	uuid.SetRand(bytes.NewReader(pattern(255)))
	u, err = uuid.NewRandom()
	if !errors.Is(err, io.ErrUnexpectedEOF) || u != uuid.Nil {
		t.Errorf("255 byte source: got %v, %v, want Nil and io.ErrUnexpectedEOF", u, err)
	}

	boom := errors.New("boom: refill failed")
	uuid.SetRand(&source{err: boom})
	u, err = uuid.NewRandom()
	if !errors.Is(err, boom) || u != uuid.Nil {
		t.Errorf("failing source: got %v, %v, want Nil and %v", u, err, boom)
	}
	v := panicOf(func() { uuid.New() })
	if perr, ok := v.(error); !ok || !errors.Is(perr, boom) {
		t.Errorf("failing source: New() panicked with %#v, want %v", v, boom)
	}
	v = panicOf(func() { uuid.NewString() })
	if perr, ok := v.(error); !ok || !errors.Is(perr, boom) {
		t.Errorf("failing source: NewString() panicked with %#v, want %v", v, boom)
	}

	// A source that can fill the pool: the pool is refilled from its start.
	good := &source{data: bytes.Repeat([]byte{0xc3}, 256)}
	uuid.SetRand(good)
	u, err = uuid.NewRandom()
	if err != nil {
		t.Fatalf("good source: unexpected error %v", err)
	}
	if u.String() != "c3c3c3c3-c3c3-43c3-83c3-c3c3c3c3c3c3" {
		t.Errorf("good source: got %q", u.String())
	}
	if good.given != 256 {
		t.Errorf("good source gave %d bytes, want 256", good.given)
	}
}

func TestDisableRandPoolDiscardsWhatIsLeft(t *testing.T) {
	defer restore()
	src := &source{data: pattern(700)}
	uuid.SetRand(src)

	uuid.EnableRandPool()
	u, err := uuid.NewRandom()
	if err != nil {
		t.Fatalf("pooled: unexpected error %v", err)
	}
	if want := v4Of(src.data[0:16]); u != want {
		t.Errorf("pooled: got %v, want %v", u, want)
	}
	if src.given != 256 {
		t.Errorf("pooled: the source gave %d bytes, want 256", src.given)
	}

	// Pool off: the next UUID is read from the source, not from the 240
	// bytes that were left in the pool.
	uuid.DisableRandPool()
	u, err = uuid.NewRandom()
	if err != nil {
		t.Fatalf("pool off: unexpected error %v", err)
	}
	if want := v4Of(src.data[256:272]); u != want {
		t.Errorf("pool off: got %v, want %v", u, want)
	}
	if src.given != 272 {
		t.Errorf("pool off: the source gave %d bytes, want 272", src.given)
	}

	// Pool on again: what was left is gone, the pool is refilled.
	uuid.EnableRandPool()
	u, err = uuid.NewRandom()
	if err != nil {
		t.Fatalf("pool on again: unexpected error %v", err)
	}
	if want := v4Of(src.data[272:288]); u != want {
		t.Errorf("pool on again: got %v, want %v", u, want)
	}
	if src.given != 528 {
		t.Errorf("pool on again: the source gave %d bytes, want 528", src.given)
	}
	u, err = uuid.NewRandom()
	if err != nil {
		t.Fatalf("pool on again, second: unexpected error %v", err)
	}
	if want := v4Of(src.data[288:304]); u != want {
		t.Errorf("pool on again, second: got %v, want %v", u, want)
	}
	if src.given != 528 {
		t.Errorf("pool on again, second: the source gave %d bytes, want 528", src.given)
	}
}

func TestPoolOffReadsNothingAhead(t *testing.T) {
	defer restore()
	// DisableRandPool without a pool in use changes nothing.
	uuid.DisableRandPool()
	src := &source{data: pattern(32)}
	uuid.SetRand(src)
	u, err := uuid.NewRandom()
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if u.String() != "00010203-0405-4607-8809-0a0b0c0d0e0f" {
		t.Errorf("got %q", u.String())
	}
	if src.given != 16 {
		t.Errorf("the source gave %d bytes, want 16", src.given)
	}
}
