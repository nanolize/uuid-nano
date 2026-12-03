//go:build nanolize

package unix_time_v7_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// maxFreshSeq is the largest sequence the clock alone can give: the
// nanoseconds within one millisecond (at most 999999) divided by 256.
const maxFreshSeq = 3906

// millis returns the 48 bit big endian number held in bytes 0 to 5.
func millis(u uuid.UUID) int64 {
	return int64(u[0])<<40 | int64(u[1])<<32 | int64(u[2])<<24 |
		int64(u[3])<<16 | int64(u[4])<<8 | int64(u[5])
}

// sequence returns the 12 bit number held in the low nibble of byte 6 and byte 7.
func sequence(u uuid.UUID) int64 {
	return int64(u[6]&0x0f)<<8 | int64(u[7])
}

// ordinal is milliseconds shifted left by 12 plus the sequence.
func ordinal(u uuid.UUID) int64 {
	return millis(u)<<12 + sequence(u)
}

// repeatReader gives the same byte for ever.
type repeatReader struct{ b byte }

func (r repeatReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = r.b
	}
	return len(p), nil
}

// failReader gives no byte and always the same error.
type failReader struct{ err error }

func (r failReader) Read(p []byte) (int, error) { return 0, r.err }

func TestNewV7VersionVariantAndClockTime(t *testing.T) {
	before := time.Now().UnixMilli()
	u, err := uuid.NewV7()
	after := time.Now().UnixMilli()
	if err != nil {
		t.Fatalf("NewV7 returned error %v", err)
	}
	if got := u.Version(); got != uuid.Version(7) {
		t.Errorf("Version() = %d, want 7", got)
	}
	if got := u.Variant(); got != uuid.RFC4122 {
		t.Errorf("Variant() = %v, want RFC4122", got)
	}
	if u[6]&0xf0 != 0x70 {
		t.Errorf("byte 6 = %#02x, want high nibble 7", u[6])
	}
	if u[8]&0xc0 != 0x80 {
		t.Errorf("byte 8 = %#02x, want top bits 10", u[8])
	}
	ms := millis(u)
	if ms < before || ms > after {
		t.Errorf("bytes 0-5 hold %d ms, want Unix milliseconds between %d and %d", ms, before, after)
	}
	// The first UUID of a process takes its sequence from the clock alone.
	if seq := sequence(u); seq > maxFreshSeq {
		t.Errorf("sequence of first UUID = %d, want at most %d", seq, maxFreshSeq)
	}
	if s := u.String(); len(s) != 36 || s[14] != '7' {
		t.Errorf("String() = %q, want 36 characters with '7' at index 14", s)
	}
}

func TestNewV7FromReaderKeepsRandomTailAllOnes(t *testing.T) {
	before := time.Now().UnixMilli()
	u, err := uuid.NewV7FromReader(repeatReader{0xff})
	after := time.Now().UnixMilli()
	if err != nil {
		t.Fatalf("NewV7FromReader returned error %v", err)
	}
	wantTail := []byte{0xbf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	if !bytes.Equal(u[8:], wantTail) {
		t.Errorf("bytes 8-15 = %x, want %x", u[8:], wantTail)
	}
	if u[6]&0xf0 != 0x70 {
		t.Errorf("byte 6 = %#02x, want high nibble 7", u[6])
	}
	// Bytes 0 to 7 no longer hold what the reader gave.
	ms := millis(u)
	if ms < before || ms > after {
		t.Errorf("bytes 0-5 hold %d ms, want Unix milliseconds between %d and %d", ms, before, after)
	}
	if u.Version() != 7 || u.Variant() != uuid.RFC4122 {
		t.Errorf("Version, Variant = %d, %v, want 7, RFC4122", u.Version(), u.Variant())
	}
}

func TestNewV7FromReaderKeepsRandomTailAllZero(t *testing.T) {
	before := time.Now().UnixMilli()
	u, err := uuid.NewV7FromReader(repeatReader{0x00})
	after := time.Now().UnixMilli()
	if err != nil {
		t.Fatalf("NewV7FromReader returned error %v", err)
	}
	wantTail := []byte{0x80, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(u[8:], wantTail) {
		t.Errorf("bytes 8-15 = %x, want %x", u[8:], wantTail)
	}
	if u[6]&0xf0 != 0x70 {
		t.Errorf("byte 6 = %#02x, want high nibble 7", u[6])
	}
	ms := millis(u)
	if ms < before || ms > after {
		t.Errorf("bytes 0-5 hold %d ms, want Unix milliseconds between %d and %d", ms, before, after)
	}
	if u == uuid.Nil {
		t.Errorf("NewV7FromReader over zero bytes returned the Nil UUID")
	}
}

func TestNewV7FromReaderCountingBytes(t *testing.T) {
	src := make([]byte, 16)
	for i := range src {
		src[i] = byte(0x40 + i)
	}
	u, err := uuid.NewV7FromReader(bytes.NewReader(src))
	if err != nil {
		t.Fatalf("NewV7FromReader returned error %v", err)
	}
	// 0x48 with the variant bits 10 is 0x88; bytes 9 to 15 are kept as read.
	wantTail := []byte{0x88, 0x49, 0x4a, 0x4b, 0x4c, 0x4d, 0x4e, 0x4f}
	if !bytes.Equal(u[8:], wantTail) {
		t.Errorf("bytes 8-15 = %x, want %x", u[8:], wantTail)
	}
	if u.Version() != 7 {
		t.Errorf("Version() = %d, want 7", u.Version())
	}
	if got, want := u.String()[18:], "-8849-4a4b4c4d4e4f"; got != want {
		t.Errorf("String() ends %q, want %q", got, want)
	}
}

func TestNewV7FromReaderSixteenBytesEachThenEOF(t *testing.T) {
	src := make([]byte, 32)
	for i := range src {
		src[i] = byte(i)
	}
	r := bytes.NewReader(src)
	u1, err := uuid.NewV7FromReader(r)
	if err != nil {
		t.Fatalf("first NewV7FromReader returned error %v", err)
	}
	if want := []byte{0x88, 9, 10, 11, 12, 13, 14, 15}; !bytes.Equal(u1[8:], want) {
		t.Errorf("first UUID bytes 8-15 = %x, want %x", u1[8:], want)
	}
	u2, err := uuid.NewV7FromReader(r)
	if err != nil {
		t.Fatalf("second NewV7FromReader returned error %v", err)
	}
	if want := []byte{0x98, 25, 26, 27, 28, 29, 30, 31}; !bytes.Equal(u2[8:], want) {
		t.Errorf("second UUID bytes 8-15 = %x, want %x", u2[8:], want)
	}
	if ordinal(u2) <= ordinal(u1) {
		t.Errorf("second UUID %v does not exceed first %v in time and sequence", u2, u1)
	}
	u3, err := uuid.NewV7FromReader(r)
	if !errors.Is(err, io.EOF) {
		t.Errorf("third NewV7FromReader error = %v, want io.EOF", err)
	}
	if u3 != uuid.Nil {
		t.Errorf("third NewV7FromReader UUID = %v, want Nil", u3)
	}
}

func TestNewV7FromReaderErrors(t *testing.T) {
	u, err := uuid.NewV7FromReader(bytes.NewReader(nil))
	if !errors.Is(err, io.EOF) {
		t.Errorf("empty reader: error = %v, want io.EOF", err)
	}
	if u != uuid.Nil {
		t.Errorf("empty reader: UUID = %v, want Nil", u)
	}

	u, err = uuid.NewV7FromReader(bytes.NewReader(make([]byte, 15)))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("15 byte reader: error = %v, want io.ErrUnexpectedEOF", err)
	}
	if u != uuid.Nil {
		t.Errorf("15 byte reader: UUID = %v, want Nil", u)
	}

	boom := errors.New("boom")
	u, err = uuid.NewV7FromReader(failReader{boom})
	if !errors.Is(err, boom) {
		t.Errorf("failing reader: error = %v, want the reader's error", err)
	}
	if u != uuid.Nil {
		t.Errorf("failing reader: UUID = %v, want Nil", u)
	}

	// A failure leaves the generator usable: the next UUID is a version 7 one.
	u, err = uuid.NewV7FromReader(repeatReader{0x11})
	if err != nil {
		t.Fatalf("after failures: NewV7FromReader returned error %v", err)
	}
	if u.Version() != 7 || !bytes.Equal(u[8:], []byte{0x91, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}) {
		t.Errorf("after failures: UUID = %v, want version 7 ending 9111-111111111111", u)
	}
}

func TestNewV7StrictlyIncreasing(t *testing.T) {
	const n = 20000
	prev, err := uuid.NewV7()
	if err != nil {
		t.Fatalf("NewV7 returned error %v", err)
	}
	first := prev
	for i := 1; i < n; i++ {
		u, err := uuid.NewV7()
		if err != nil {
			t.Fatalf("NewV7 call %d returned error %v", i, err)
		}
		if u.Version() != 7 || u.Variant() != uuid.RFC4122 {
			t.Fatalf("call %d: Version, Variant = %d, %v, want 7, RFC4122", i, u.Version(), u.Variant())
		}
		if ordinal(u) <= ordinal(prev) {
			t.Fatalf("call %d: %v does not exceed %v in time and sequence", i, u, prev)
		}
		if bytes.Compare(u[:8], prev[:8]) <= 0 {
			t.Fatalf("call %d: first 8 bytes %x do not exceed %x", i, u[:8], prev[:8])
		}
		if u.String() <= prev.String() {
			t.Fatalf("call %d: %v does not sort after %v", i, u, prev)
		}
		prev = u
	}
	// n strictly increasing numbers span at least n-1.
	if d := ordinal(prev) - ordinal(first); d < n-1 {
		t.Errorf("last minus first = %d, want at least %d", d, n-1)
	}
}

func TestNewV7FromReaderConstantReaderStrictlyIncreasing(t *testing.T) {
	// With the same random bytes every time, UUIDs differ only by time and
	// sequence, and calls come faster than the clock's 256ns sequence step.
	const n = 20000
	r := repeatReader{0xa5}
	wantTail := []byte{0xa5, 0xa5, 0xa5, 0xa5, 0xa5, 0xa5, 0xa5, 0xa5}
	var prev uuid.UUID
	for i := 0; i < n; i++ {
		u, err := uuid.NewV7FromReader(r)
		if err != nil {
			t.Fatalf("call %d returned error %v", i, err)
		}
		if !bytes.Equal(u[8:], wantTail) {
			t.Fatalf("call %d: bytes 8-15 = %x, want %x", i, u[8:], wantTail)
		}
		if u[6]&0xf0 != 0x70 {
			t.Fatalf("call %d: byte 6 = %#02x, want high nibble 7", i, u[6])
		}
		if i > 0 && ordinal(u) <= ordinal(prev) {
			t.Fatalf("call %d: %v does not exceed %v in time and sequence", i, u, prev)
		}
		prev = u
	}
}

func TestNewV7AndFromReaderShareOneSequence(t *testing.T) {
	r := repeatReader{0x00}
	var prev uuid.UUID
	for i := 0; i < 5000; i++ {
		var u uuid.UUID
		var err error
		if i%2 == 0 {
			u, err = uuid.NewV7()
		} else {
			u, err = uuid.NewV7FromReader(r)
		}
		if err != nil {
			t.Fatalf("call %d returned error %v", i, err)
		}
		if i > 0 && ordinal(u) <= ordinal(prev) {
			t.Fatalf("call %d: %v does not exceed %v in time and sequence", i, u, prev)
		}
		prev = u
	}
}

func TestNewV7ConcurrentCallsNeverRepeatTimeAndSequence(t *testing.T) {
	const workers, each = 8, 2000
	results := make([][]int64, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			out := make([]int64, 0, each)
			for i := 0; i < each; i++ {
				u, err := uuid.NewV7()
				if err != nil {
					errs[w] = err
					return
				}
				out = append(out, int64(binary.BigEndian.Uint64(u[:8])))
			}
			results[w] = out
		}(w)
	}
	wg.Wait()
	var all []int64
	for w := 0; w < workers; w++ {
		if errs[w] != nil {
			t.Fatalf("worker %d: NewV7 returned error %v", w, errs[w])
		}
		if len(results[w]) != each {
			t.Fatalf("worker %d made %d UUIDs, want %d", w, len(results[w]), each)
		}
		for i := 1; i < each; i++ {
			if results[w][i] <= results[w][i-1] {
				t.Fatalf("worker %d: UUID %d does not exceed UUID %d in its first 8 bytes", w, i, i-1)
			}
		}
		all = append(all, results[w]...)
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	for i := 1; i < len(all); i++ {
		if all[i] == all[i-1] {
			t.Fatalf("two UUIDs share the first 8 bytes %#016x", uint64(all[i]))
		}
	}
	if len(all) != workers*each {
		t.Errorf("collected %d UUIDs, want %d", len(all), workers*each)
	}
}

func TestNewV7TakesRandomBitsFromSetRand(t *testing.T) {
	defer uuid.SetRand(nil)
	uuid.SetRand(repeatReader{0x3c})
	before := time.Now().UnixMilli()
	u, err := uuid.NewV7()
	if err != nil {
		t.Fatalf("NewV7 returned error %v", err)
	}
	// 0x3c with the variant bits 10 is 0xbc.
	wantTail := []byte{0xbc, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c}
	if !bytes.Equal(u[8:], wantTail) {
		t.Errorf("bytes 8-15 = %x, want %x", u[8:], wantTail)
	}
	if u.Version() != 7 {
		t.Errorf("Version() = %d, want 7", u.Version())
	}
	// Earlier UUIDs of the process may have moved the generator ahead of the
	// clock, never behind it.
	if ms := millis(u); ms < before {
		t.Errorf("bytes 0-5 hold %d ms, want at least the Unix milliseconds %d read before the call", ms, before)
	}

	boom := errors.New("no entropy")
	uuid.SetRand(failReader{boom})
	u, err = uuid.NewV7()
	if !errors.Is(err, boom) {
		t.Errorf("failing random source: error = %v, want the source's error", err)
	}
	if u != uuid.Nil {
		t.Errorf("failing random source: UUID = %v, want Nil", u)
	}
}

func TestNewV7WithRandPoolEnabled(t *testing.T) {
	uuid.EnableRandPool()
	defer uuid.DisableRandPool()
	var prev uuid.UUID
	for i := 0; i < 40; i++ {
		before := time.Now().UnixMilli()
		u, err := uuid.NewV7()
		if err != nil {
			t.Fatalf("call %d returned error %v", i, err)
		}
		if u.Version() != 7 || u.Variant() != uuid.RFC4122 {
			t.Fatalf("call %d: Version, Variant = %d, %v, want 7, RFC4122", i, u.Version(), u.Variant())
		}
		// Earlier UUIDs of the process may have moved the generator ahead of
		// the clock, never behind it.
		if ms := millis(u); ms < before {
			t.Errorf("call %d: bytes 0-5 hold %d ms, want at least the Unix milliseconds %d read before the call", i, ms, before)
		}
		if i > 0 && ordinal(u) <= ordinal(prev) {
			t.Fatalf("call %d: %v does not exceed %v in time and sequence", i, u, prev)
		}
		prev = u
	}
}
