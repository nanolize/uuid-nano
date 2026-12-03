//go:build nanolize

package randomv4

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/google/uuid"
)

// seqBytes returns n bytes, the i-th being byte(start + i).
func seqBytes(start, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(start + i)
	}
	return b
}

// asV4 is what RFC 4122 makes of 16 random bytes: the version nibble of
// byte 6 becomes 4, the two top bits of byte 8 become 10.
func asV4(b []byte) uuid.UUID {
	var u uuid.UUID
	copy(u[:], b)
	u[6] = (u[6] & 0x0f) | 0x40
	u[8] = (u[8] & 0x3f) | 0x80
	return u
}

// failAfter hands out the bytes of data, at most chunk a call, and then
// fails every call with err.
type failAfter struct {
	data  []byte
	chunk int
	err   error
	calls int
}

func (f *failAfter) Read(p []byte) (int, error) {
	f.calls++
	if len(f.data) == 0 {
		return 0, f.err
	}
	n := len(p)
	if n > f.chunk {
		n = f.chunk
	}
	if n > len(f.data) {
		n = len(f.data)
	}
	copy(p, f.data[:n])
	f.data = f.data[n:]
	return n, nil
}

func TestFromReaderSequentialBytes(t *testing.T) {
	got, err := uuid.NewRandomFromReader(bytes.NewReader(seqBytes(0, 16)))
	if err != nil {
		t.Fatalf("NewRandomFromReader: unexpected error %v", err)
	}
	want := uuid.UUID{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x46, 0x07, 0x88, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}
	if got != want {
		t.Errorf("got % x, want % x", got[:], want[:])
	}
	if s := got.String(); s != "00010203-0405-4607-8809-0a0b0c0d0e0f" {
		t.Errorf("String() = %q", s)
	}
	if v := got.Version(); v != uuid.Version(4) {
		t.Errorf("Version() = %d, want 4", v)
	}
	if v := got.Variant(); v != uuid.RFC4122 {
		t.Errorf("Variant() = %v, want RFC4122", v)
	}
}

func TestFromReaderAllZeroBytes(t *testing.T) {
	got, err := uuid.NewRandomFromReader(bytes.NewReader(make([]byte, 16)))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if s := got.String(); s != "00000000-0000-4000-8000-000000000000" {
		t.Errorf("all zero bytes gave %q", s)
	}
	if got == uuid.Nil {
		t.Errorf("a successful read must not give the Nil UUID")
	}
}

func TestFromReaderAllOneBits(t *testing.T) {
	got, err := uuid.NewRandomFromReader(bytes.NewReader(bytes.Repeat([]byte{0xff}, 16)))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if s := got.String(); s != "ffffffff-ffff-4fff-bfff-ffffffffffff" {
		t.Errorf("all 0xff bytes gave %q", s)
	}
}

func TestFromReaderTextBytes(t *testing.T) {
	got, err := uuid.NewRandomFromReader(strings.NewReader("8059ddhdle77cb52"))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	// "8059ddhdle77cb52" is 38 30 35 39 64 64 68 64 6c 65 37 37 63 62 35 32.
	if s := got.String(); s != "38303539-6464-4864-ac65-373763623532" {
		t.Errorf("got %q", s)
	}
}

func TestFromReaderEveryByteValue(t *testing.T) {
	for b := 0; b < 256; b++ {
		got, err := uuid.NewRandomFromReader(bytes.NewReader(bytes.Repeat([]byte{byte(b)}, 16)))
		if err != nil {
			t.Fatalf("byte %#02x: unexpected error %v", b, err)
		}
		for i := 0; i < 16; i++ {
			want := byte(b)
			switch i {
			case 6:
				want = byte(b)&0x0f | 0x40
			case 8:
				want = byte(b)&0x3f | 0x80
			}
			if got[i] != want {
				t.Errorf("byte %#02x: uuid[%d] = %#02x, want %#02x", b, i, got[i], want)
			}
		}
		if got.Version() != uuid.Version(4) {
			t.Errorf("byte %#02x: Version() = %d, want 4", b, got.Version())
		}
		if got.Variant() != uuid.RFC4122 {
			t.Errorf("byte %#02x: Variant() = %v, want RFC4122", b, got.Variant())
		}
	}
}

func TestFromReaderTakesSixteenBytesPerCall(t *testing.T) {
	src := seqBytes(0x20, 40)
	r := bytes.NewReader(src)

	first, err := uuid.NewRandomFromReader(r)
	if err != nil {
		t.Fatalf("first call: unexpected error %v", err)
	}
	if want := asV4(src[0:16]); first != want {
		t.Errorf("first = %v, want %v", first, want)
	}
	if first.String() != "20212223-2425-4627-a829-2a2b2c2d2e2f" {
		t.Errorf("first = %q", first.String())
	}
	if r.Len() != 24 {
		t.Errorf("after the first call %d bytes are left, want 24", r.Len())
	}

	second, err := uuid.NewRandomFromReader(r)
	if err != nil {
		t.Fatalf("second call: unexpected error %v", err)
	}
	if want := asV4(src[16:32]); second != want {
		t.Errorf("second = %v, want %v", second, want)
	}
	if second.String() != "30313233-3435-4637-b839-3a3b3c3d3e3f" {
		t.Errorf("second = %q", second.String())
	}
	if r.Len() != 8 {
		t.Errorf("after the second call %d bytes are left, want 8", r.Len())
	}

	// Eight bytes are left: a short read.
	third, err := uuid.NewRandomFromReader(r)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("third call: err = %v, want io.ErrUnexpectedEOF", err)
	}
	if third != uuid.Nil {
		t.Errorf("third call: got %v, want the Nil UUID", third)
	}

	// Nothing is left.
	fourth, err := uuid.NewRandomFromReader(r)
	if !errors.Is(err, io.EOF) {
		t.Errorf("fourth call: err = %v, want io.EOF", err)
	}
	if fourth != uuid.Nil {
		t.Errorf("fourth call: got %v, want the Nil UUID", fourth)
	}
}

func TestFromReaderEmptyReader(t *testing.T) {
	got, err := uuid.NewRandomFromReader(bytes.NewReader(nil))
	if !errors.Is(err, io.EOF) {
		t.Errorf("err = %v, want io.EOF", err)
	}
	if got != uuid.Nil {
		t.Errorf("got %v, want the Nil UUID", got)
	}
}

func TestFromReaderShortReaders(t *testing.T) {
	for _, n := range []int{1, 8, 15} {
		got, err := uuid.NewRandomFromReader(bytes.NewReader(bytes.Repeat([]byte{0xab}, n)))
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("%d bytes: err = %v, want io.ErrUnexpectedEOF", n, err)
		}
		if got != uuid.Nil {
			t.Errorf("%d bytes: got %v, want the Nil UUID", n, got)
		}
	}
}

func TestFromReaderReturnsTheReadersError(t *testing.T) {
	boom := errors.New("boom: entropy source broken")

	got, err := uuid.NewRandomFromReader(&failAfter{chunk: 16, err: boom})
	if !errors.Is(err, boom) {
		t.Errorf("failing reader: err = %v, want %v", err, boom)
	}
	if err == nil || err.Error() != "boom: entropy source broken" {
		t.Errorf("failing reader: err = %v, want the reader's message", err)
	}
	if got != uuid.Nil {
		t.Errorf("failing reader: got %v, want the Nil UUID", got)
	}

	// Ten bytes arrive before the reader fails: still Nil and that error.
	got, err = uuid.NewRandomFromReader(&failAfter{data: bytes.Repeat([]byte{0x77}, 10), chunk: 16, err: boom})
	if !errors.Is(err, boom) {
		t.Errorf("reader failing after 10 bytes: err = %v, want %v", err, boom)
	}
	if got != uuid.Nil {
		t.Errorf("reader failing after 10 bytes: got %v, want the Nil UUID", got)
	}
}

func TestFromReaderKeepsReadingUntilFull(t *testing.T) {
	// One byte a call.
	got, err := uuid.NewRandomFromReader(iotest.OneByteReader(bytes.NewReader(seqBytes(0xf0, 16))))
	if err != nil {
		t.Fatalf("one byte a call: unexpected error %v", err)
	}
	if s := got.String(); s != "f0f1f2f3-f4f5-46f7-b8f9-fafbfcfdfeff" {
		t.Errorf("one byte a call: got %q", s)
	}

	// Five bytes a call, the reader fails only after the sixteenth byte.
	fa := &failAfter{data: seqBytes(0, 16), chunk: 5, err: errors.New("too late to matter")}
	got, err = uuid.NewRandomFromReader(fa)
	if err != nil {
		t.Fatalf("five bytes a call: unexpected error %v", err)
	}
	if s := got.String(); s != "00010203-0405-4607-8809-0a0b0c0d0e0f" {
		t.Errorf("five bytes a call: got %q", s)
	}
	if len(fa.data) != 0 {
		t.Errorf("five bytes a call: %d bytes were not read", len(fa.data))
	}
}

func TestFromReaderSixteenBytesTogetherWithEOF(t *testing.T) {
	// The reader returns its sixteen bytes and io.EOF in one call; a full
	// read is no error.
	got, err := uuid.NewRandomFromReader(iotest.DataErrReader(bytes.NewReader(seqBytes(0x10, 16))))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if s := got.String(); s != "10111213-1415-4617-9819-1a1b1c1d1e1f" {
		t.Errorf("got %q", s)
	}
}

func TestFromReaderIgnoresPackageSourceAndPool(t *testing.T) {
	defer uuid.SetRand(nil)
	defer uuid.DisableRandPool()

	pkg := &failAfter{chunk: 16, err: errors.New("package source must not be read")}
	uuid.SetRand(pkg)

	got, err := uuid.NewRandomFromReader(bytes.NewReader(seqBytes(0x40, 16)))
	if err != nil {
		t.Fatalf("pool off: unexpected error %v", err)
	}
	if s := got.String(); s != "40414243-4445-4647-8849-4a4b4c4d4e4f" {
		t.Errorf("pool off: got %q", s)
	}

	uuid.EnableRandPool()
	got, err = uuid.NewRandomFromReader(bytes.NewReader(seqBytes(0x50, 16)))
	if err != nil {
		t.Fatalf("pool on: unexpected error %v", err)
	}
	if s := got.String(); s != "50515253-5455-4657-9859-5a5b5c5d5e5f" {
		t.Errorf("pool on: got %q", s)
	}
	if pkg.calls != 0 {
		t.Errorf("the package source was read %d times, want 0", pkg.calls)
	}
}
