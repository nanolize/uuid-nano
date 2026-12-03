package uuid

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sync"
)

type UUID [16]byte

type Version byte

type Variant byte

type UUIDs []UUID

const (
	Invalid = Variant(iota)
	RFC4122
	Reserved
	Microsoft
	Future

	Standard = RFC4122
)

var (
	rander      = rand.Reader
	poolEnabled bool
	poolMu      sync.Mutex
	pool        [256]byte
	poolPos     = len(pool) // next unused byte of pool; len(pool) means empty

	ErrInvalidUUIDFormat      = errors.New("invalid UUID format")
	ErrInvalidBracketedFormat = errors.New("invalid bracketed UUID format")
	ErrInvalidURNPrefix       = URNPrefixError{}
	ErrInvalidLength          = invalidLengthError{}
)

type URNPrefixError struct{ prefix string }

func (e URNPrefixError) Error() string { return fmt.Sprintf("invalid urn prefix: %q", e.prefix) }

func (e URNPrefixError) Is(target error) bool {
	_, ok := target.(URNPrefixError)
	return ok
}

type invalidLengthError struct{ len int }

func (e invalidLengthError) Error() string { return fmt.Sprintf("invalid UUID length: %d", e.len) }

func (e invalidLengthError) Is(target error) bool {
	_, ok := target.(invalidLengthError)
	return ok
}

func IsInvalidLengthError(err error) bool { return errors.Is(err, ErrInvalidLength) }

// Parse must not copy s: ParseBytes neither keeps nor changes its argument, which lets the compiler convert in place.
func Parse(s string) (UUID, error) { return ParseBytes([]byte(s)) }

// hexVals[c] is the value of the hex digit c, or 255.
var hexVals = func() (t [256]byte) {
	for i := range t {
		t[i] = 255
	}
	for i, c := range "0123456789abcdefABCDEF" {
		t[c] = byte(i - i/16*6)
	}
	return
}()

// A failed ParseBytes returns the bytes decoded so far; the 32 digit form also stores the failing byte, a bad digit counting as 255.
func ParseBytes(b []byte) (UUID, error) {
	var uuid UUID
	switch len(b) {
	case 32, 36:
	case 38:
		b = b[1:37]
	case 45:
		if !bytes.EqualFold(b[:9], []byte("urn:uuid:")) {
			return uuid, URNPrefixError{string(b[:9])}
		}
		b = b[9:]
	default:
		return uuid, invalidLengthError{len(b)}
	}
	dashed := len(b) == 36
	if dashed && (b[8] != '-' || b[13] != '-' || b[18] != '-' || b[23] != '-') {
		return uuid, ErrInvalidUUIDFormat
	}
	x := 0
	for i := range uuid {
		if dashed && (x == 8 || x == 13 || x == 18 || x == 23) {
			x++
		}
		hi, lo := hexVals[b[x]], hexVals[b[x+1]]
		bad := hi|lo == 255
		if !bad || !dashed {
			uuid[i] = hi<<4 | lo
		}
		if bad {
			return uuid, ErrInvalidUUIDFormat
		}
		x += 2
	}
	return uuid, nil
}

func MustParse(s string) UUID {
	uuid, err := Parse(s)
	if err != nil {
		panic("uuid: Parse(" + s + "): " + err.Error())
	}
	return uuid
}

func FromBytes(b []byte) (uuid UUID, err error) {
	err = uuid.UnmarshalBinary(b)
	return
}

func Must(uuid UUID, err error) UUID {
	if err != nil {
		panic(err)
	}
	return uuid
}

func Validate(s string) error {
	if len(s) == 38 && (s[0] != '{' || s[37] != '}') {
		return ErrInvalidBracketedFormat
	}
	_, err := Parse(s)
	return err
}

// encodeHex writes the 36 byte canonical form of uuid to dst and returns dst.
func encodeHex(dst []byte, uuid UUID) []byte {
	hex.Encode(dst, uuid[:4])
	hex.Encode(dst[9:], uuid[4:6])
	hex.Encode(dst[14:], uuid[6:8])
	hex.Encode(dst[19:], uuid[8:10])
	hex.Encode(dst[24:], uuid[10:])
	dst[8], dst[13], dst[18], dst[23] = '-', '-', '-', '-'
	return dst
}

func (uuid UUID) String() string {
	var b [36]byte
	return string(encodeHex(b[:], uuid))
}

func (uuid UUID) URN() string {
	b := []byte("urn:uuid:00000000-0000-0000-0000-000000000000")
	encodeHex(b[9:], uuid)
	return string(b)
}

func (uuid UUID) Variant() Variant {
	switch b := uuid[8]; {
	case b>>6 == 2:
		return RFC4122
	case b>>5 == 6:
		return Microsoft
	case b>>5 == 7:
		return Future
	}
	return Reserved
}

func (uuid UUID) Version() Version { return Version(uuid[6] >> 4) }

func (v Version) String() string {
	s := fmt.Sprintf("VERSION_%d", v)
	if v > 15 {
		s = "BAD_" + s
	}
	return s
}

// enumName is names[i], or bad followed by the number i when there is no such name.
func enumName(i byte, bad string, names ...string) string {
	if int(i) < len(names) {
		return names[i]
	}
	return fmt.Sprintf("%s%d", bad, i)
}

func (v Variant) String() string {
	return enumName(byte(v), "BadVariant", "Invalid", "RFC4122", "Reserved", "Microsoft", "Future")
}

func Compare(a, b UUID) int { return bytes.Compare(a[:], b[:]) }

func (uuids UUIDs) Strings() []string {
	s := make([]string, len(uuids))
	for i, uuid := range uuids {
		s[i] = uuid.String()
	}
	return s
}

func SetRand(r io.Reader) {
	if r == nil {
		r = rand.Reader
	}
	rander = r
}

func EnableRandPool() { poolEnabled = true }

func DisableRandPool() {
	poolEnabled = false
	poolMu.Lock()
	poolPos = len(pool)
	poolMu.Unlock()
}

func randomBits(b []byte) {
	if _, err := io.ReadFull(rander, b); err != nil {
		panic(err.Error())
	}
}
