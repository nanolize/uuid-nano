//go:build nanolize

package namebased_test

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// want turns a canonical UUID text into its 16 bytes without the project's parser.
func want(t *testing.T, s string) uuid.UUID {
	t.Helper()
	raw, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	if err != nil || len(raw) != 16 {
		t.Fatalf("bad expected value %q in the test itself", s)
	}
	var u uuid.UUID
	copy(u[:], raw)
	return u
}

// text renders 16 bytes in the canonical form without the project's formatter.
func text(u uuid.UUID) string {
	h := hex.EncodeToString(u[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func check(t *testing.T, what string, got uuid.UUID, expected string) {
	t.Helper()
	if got != want(t, expected) {
		t.Errorf("%s: got %s, want %s", what, text(got), expected)
	}
}

// recorder is a hash a user could write: it keeps what was written since the
// last Reset and answers Sum with a fixed digest.
type recorder struct {
	resets  int
	written []byte
	digest  []byte
}

func (r *recorder) Write(p []byte) (int, error) {
	r.written = append(r.written, p...)
	return len(p), nil
}
func (r *recorder) Sum(b []byte) []byte { return append(b, r.digest...) }
func (r *recorder) Reset()              { r.resets++; r.written = nil }
func (r *recorder) Size() int           { return len(r.digest) }
func (r *recorder) BlockSize() int      { return 64 }

func TestNewMD5KnownValues(t *testing.T) {
	cases := []struct {
		name  string
		space uuid.UUID
		data  []byte
		want  string
	}{
		{"DNS python.org", uuid.NameSpaceDNS, []byte("python.org"), "6fa459ea-ee8a-3ca4-894e-db77e160355e"},
		{"DNS www.example.com", uuid.NameSpaceDNS, []byte("www.example.com"), "5df41881-3aed-3515-88a7-2f4a814cf09e"},
		{"DNS one byte", uuid.NameSpaceDNS, []byte("a"), "4c104dd0-4821-30d5-9ce3-0e7a1f8b7c0d"},
		{"DNS NUL byte", uuid.NameSpaceDNS, []byte{0x00}, "219205a0-4037-3119-838c-7fc7529640de"},
		{"DNS binary", uuid.NameSpaceDNS, []byte{0xff, 0x00, 0x80}, "a369863b-8183-344d-94bb-627175b23fb0"},
		{"DNS UTF-8", uuid.NameSpaceDNS, []byte("héllo"), "125291b7-31ce-3f96-8db2-cbbaaca21645"},
		{"URL python.org", uuid.NameSpaceURL, []byte("python.org"), "22fe6191-c161-3d86-a432-a81f343eda08"},
		{"OID python.org", uuid.NameSpaceOID, []byte("python.org"), "edc9f521-7078-3737-aeed-76056ffc7959"},
		{"X500 python.org", uuid.NameSpaceX500, []byte("python.org"), "94c1b751-792a-3c8b-8eb7-95ea2c6645bb"},
		{"Nil python.org", uuid.Nil, []byte("python.org"), "0421fac3-a9c6-3ea3-aee8-8f20aff3f278"},
		{"Max python.org", uuid.Max, []byte("python.org"), "74013f1a-fb30-3086-ab48-de2a19839698"},
		// 16+39 bytes fill one MD5 block's payload exactly, 16+40 and 16+48 spill over.
		{"DNS 39 x", uuid.NameSpaceDNS, bytes.Repeat([]byte("x"), 39), "9d902192-c4ec-3728-9fea-143008550e51"},
		{"DNS 40 x", uuid.NameSpaceDNS, bytes.Repeat([]byte("x"), 40), "86fe7d7e-7301-3ac7-88ce-33c35da4750e"},
		{"DNS 48 x", uuid.NameSpaceDNS, bytes.Repeat([]byte("x"), 48), "0ab17325-9505-3328-9d17-eff4a7e95f21"},
		{"DNS 100000 bytes", uuid.NameSpaceDNS, bytes.Repeat([]byte("ab"), 50000), "d08de42d-cf8f-33b7-9a21-1822da9c52dc"},
	}
	for _, c := range cases {
		check(t, "NewMD5 "+c.name, uuid.NewMD5(c.space, c.data), c.want)
	}
}

func TestNewSHA1KnownValues(t *testing.T) {
	cases := []struct {
		name  string
		space uuid.UUID
		data  []byte
		want  string
	}{
		{"DNS python.org", uuid.NameSpaceDNS, []byte("python.org"), "886313e1-3b8a-5372-9b90-0c9aee199e5d"},
		{"DNS www.example.com", uuid.NameSpaceDNS, []byte("www.example.com"), "2ed6657d-e927-568b-95e1-2665a8aea6a2"},
		{"DNS one byte", uuid.NameSpaceDNS, []byte("a"), "4f3f2898-69e3-5a0d-820a-c4e87987dbce"},
		{"DNS NUL byte", uuid.NameSpaceDNS, []byte{0x00}, "d73aaa6c-907e-57b0-8739-29487068eee4"},
		{"DNS binary", uuid.NameSpaceDNS, []byte{0xff, 0x00, 0x80}, "72407ae4-b3f3-5540-9eea-24279712bae7"},
		{"DNS UTF-8", uuid.NameSpaceDNS, []byte("héllo"), "5ca283f8-ff14-58cb-ba86-bf52120a3414"},
		{"URL python.org", uuid.NameSpaceURL, []byte("python.org"), "7af94e2b-4dd9-50f0-9c9a-8a48519bdef0"},
		{"OID python.org", uuid.NameSpaceOID, []byte("python.org"), "cd5d0bff-2444-5d26-ab53-4f7db1cb733d"},
		{"X500 python.org", uuid.NameSpaceX500, []byte("python.org"), "e9246a06-296f-5b50-be57-0519806c97e8"},
		{"Nil python.org", uuid.Nil, []byte("python.org"), "93128362-2d8d-548e-84ff-e93cd1378be5"},
		{"Max python.org", uuid.Max, []byte("python.org"), "a41f099a-490a-57aa-a997-7dbcd912c96e"},
		{"DNS 39 x", uuid.NameSpaceDNS, bytes.Repeat([]byte("x"), 39), "2f80c0d1-1c62-579f-8d68-e61ad5592c9b"},
		{"DNS 40 x", uuid.NameSpaceDNS, bytes.Repeat([]byte("x"), 40), "e56fd57a-7633-5e1d-8f80-70e05ac413e5"},
		{"DNS 48 x", uuid.NameSpaceDNS, bytes.Repeat([]byte("x"), 48), "83993b6c-dea9-55ca-be5b-9989c85943fc"},
		{"DNS 100000 bytes", uuid.NameSpaceDNS, bytes.Repeat([]byte("ab"), 50000), "f61a0c1b-a9a7-562a-bf89-6cfa13edf3ff"},
	}
	for _, c := range cases {
		check(t, "NewSHA1 "+c.name, uuid.NewSHA1(c.space, c.data), c.want)
	}
}

// An empty name and a nil name hash the namespace bytes alone.
func TestEmptyAndNilName(t *testing.T) {
	check(t, "NewMD5 DNS empty", uuid.NewMD5(uuid.NameSpaceDNS, []byte{}), "c87ee674-4ddc-3efe-a74e-dfe25da5d7b3")
	check(t, "NewMD5 DNS nil", uuid.NewMD5(uuid.NameSpaceDNS, nil), "c87ee674-4ddc-3efe-a74e-dfe25da5d7b3")
	check(t, "NewSHA1 DNS empty", uuid.NewSHA1(uuid.NameSpaceDNS, []byte{}), "4ebd0208-8328-5d69-8c44-ec50939c0967")
	check(t, "NewSHA1 DNS nil", uuid.NewSHA1(uuid.NameSpaceDNS, nil), "4ebd0208-8328-5d69-8c44-ec50939c0967")
	check(t, "NewMD5 Nil empty", uuid.NewMD5(uuid.Nil, nil), "4ae71336-e44b-39bf-b9d2-752e234818a5")
	check(t, "NewSHA1 Nil empty", uuid.NewSHA1(uuid.Nil, nil), "e129f27c-5103-5c5c-844b-cdf0a15e160d")
	check(t, "NewMD5 Max empty", uuid.NewMD5(uuid.Max, nil), "8d79cbc9-a4ec-3de1-92fc-91ba625b13c2")
	check(t, "NewSHA1 Max empty", uuid.NewSHA1(uuid.Max, nil), "52e0e9d4-f46c-57ca-9bcb-0708d1863369")
}

// The well-known values, and each of them used as a namespace.
func TestWellKnownUUIDs(t *testing.T) {
	check(t, "NameSpaceDNS", uuid.NameSpaceDNS, "6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	check(t, "NameSpaceURL", uuid.NameSpaceURL, "6ba7b811-9dad-11d1-80b4-00c04fd430c8")
	check(t, "NameSpaceOID", uuid.NameSpaceOID, "6ba7b812-9dad-11d1-80b4-00c04fd430c8")
	check(t, "NameSpaceX500", uuid.NameSpaceX500, "6ba7b814-9dad-11d1-80b4-00c04fd430c8")
	check(t, "Nil", uuid.Nil, "00000000-0000-0000-0000-000000000000")
	check(t, "Max", uuid.Max, "ffffffff-ffff-ffff-ffff-ffffffffffff")
	if uuid.Nil != (uuid.UUID{}) {
		t.Errorf("Nil is not the zero UUID: %s", text(uuid.Nil))
	}
	for i, b := range uuid.Max {
		if b != 0xff {
			t.Errorf("Max byte %d = %#02x, want 0xff", i, b)
		}
	}

	check(t, "NewMD5 DNS", uuid.NewMD5(uuid.NameSpaceDNS, []byte("www.example.com")), "5df41881-3aed-3515-88a7-2f4a814cf09e")
	check(t, "NewMD5 URL", uuid.NewMD5(uuid.NameSpaceURL, []byte("www.example.com")), "a777199a-c522-31c4-8f4b-335feec7215b")
	check(t, "NewMD5 OID", uuid.NewMD5(uuid.NameSpaceOID, []byte("www.example.com")), "c2c1e4de-6589-389e-9375-32a90c6a83a8")
	check(t, "NewMD5 X500", uuid.NewMD5(uuid.NameSpaceX500, []byte("www.example.com")), "f4ea5e25-91d4-38b0-b74f-af6c57210cae")
	check(t, "NewMD5 Nil", uuid.NewMD5(uuid.Nil, []byte("www.example.com")), "e1dbb77c-40ca-39dd-a59b-3973a877b11b")
	check(t, "NewMD5 Max", uuid.NewMD5(uuid.Max, []byte("www.example.com")), "24ee1ef6-7a07-3d3c-becc-73acb814a207")
	check(t, "NewSHA1 DNS", uuid.NewSHA1(uuid.NameSpaceDNS, []byte("www.example.com")), "2ed6657d-e927-568b-95e1-2665a8aea6a2")
	check(t, "NewSHA1 URL", uuid.NewSHA1(uuid.NameSpaceURL, []byte("www.example.com")), "b63cdfa4-3df9-568e-97ae-006c5b8fd652")
	check(t, "NewSHA1 OID", uuid.NewSHA1(uuid.NameSpaceOID, []byte("www.example.com")), "a5e87d3b-479e-52da-b98a-db251a851854")
	check(t, "NewSHA1 X500", uuid.NewSHA1(uuid.NameSpaceX500, []byte("www.example.com")), "a1d3adb1-15b7-5395-a05f-9051a08769a2")
	check(t, "NewSHA1 Nil", uuid.NewSHA1(uuid.Nil, []byte("www.example.com")), "399fc331-be2b-5b56-b676-d6f38dae5aaa")
	check(t, "NewSHA1 Max", uuid.NewSHA1(uuid.Max, []byte("www.example.com")), "8a315bc9-eb0b-5330-8d92-2f3b7b55e0ac")
}

// NewMD5 is NewHash with MD5 and version 3, NewSHA1 is NewHash with SHA-1 and version 5.
func TestNewHashWithMD5AndSHA1(t *testing.T) {
	spaces := []uuid.UUID{uuid.NameSpaceDNS, uuid.NameSpaceURL, uuid.NameSpaceOID, uuid.NameSpaceX500, uuid.Nil, uuid.Max}
	names := [][]byte{nil, []byte("a"), []byte("python.org"), {0x00, 0xff}, bytes.Repeat([]byte("z"), 200)}
	for _, space := range spaces {
		for _, name := range names {
			viaHash := uuid.NewHash(md5.New(), space, name, 3)
			if direct := uuid.NewMD5(space, name); viaHash != direct {
				t.Errorf("NewHash(md5, %s, %q, 3) = %s, NewMD5 = %s", text(space), name, text(viaHash), text(direct))
			}
			viaHash = uuid.NewHash(sha1.New(), space, name, 5)
			if direct := uuid.NewSHA1(space, name); viaHash != direct {
				t.Errorf("NewHash(sha1, %s, %q, 5) = %s, NewSHA1 = %s", text(space), name, text(viaHash), text(direct))
			}
		}
	}
	check(t, "NewHash md5 v3", uuid.NewHash(md5.New(), uuid.NameSpaceDNS, []byte("python.org"), 3), "6fa459ea-ee8a-3ca4-894e-db77e160355e")
	check(t, "NewHash sha1 v5", uuid.NewHash(sha1.New(), uuid.NameSpaceDNS, []byte("python.org"), 5), "886313e1-3b8a-5372-9b90-0c9aee199e5d")
}

// Only the low four bits of version reach the UUID, and only its version field changes.
func TestNewHashVersionField(t *testing.T) {
	cases := []struct {
		version int
		want    string
	}{
		{0, "6fa459ea-ee8a-0ca4-894e-db77e160355e"},
		{1, "6fa459ea-ee8a-1ca4-894e-db77e160355e"},
		{3, "6fa459ea-ee8a-3ca4-894e-db77e160355e"},
		{5, "6fa459ea-ee8a-5ca4-894e-db77e160355e"},
		{15, "6fa459ea-ee8a-fca4-894e-db77e160355e"},
		{16, "6fa459ea-ee8a-0ca4-894e-db77e160355e"},
		{19, "6fa459ea-ee8a-3ca4-894e-db77e160355e"},
		{0x35, "6fa459ea-ee8a-5ca4-894e-db77e160355e"},
		{255, "6fa459ea-ee8a-fca4-894e-db77e160355e"},
		{-1, "6fa459ea-ee8a-fca4-894e-db77e160355e"},
		{-16, "6fa459ea-ee8a-0ca4-894e-db77e160355e"},
	}
	for _, c := range cases {
		got := uuid.NewHash(md5.New(), uuid.NameSpaceDNS, []byte("python.org"), c.version)
		if got != want(t, c.want) {
			t.Errorf("version %d: got %s, want %s", c.version, text(got), c.want)
		}
		if v := got.Version(); v != uuid.Version(c.version&0xf) {
			t.Errorf("version %d: Version() = %d, want %d", c.version, v, c.version&0xf)
		}
		if v := got.Variant(); v != uuid.RFC4122 {
			t.Errorf("version %d: Variant() = %d, want RFC4122 (%d)", c.version, v, uuid.RFC4122)
		}
	}
}

// The digest's first 16 bytes are taken as they are, except the version
// nibble and the two variant bits.
func TestNewHashVersionAndVariantBits(t *testing.T) {
	ones := bytes.Repeat([]byte{0xff}, 16)
	zeros := make([]byte, 16)
	cases := []struct {
		name    string
		digest  []byte
		version int
		want    string
	}{
		{"all ones v0", ones, 0, "ffffffff-ffff-0fff-bfff-ffffffffffff"},
		{"all ones v15", ones, 15, "ffffffff-ffff-ffff-bfff-ffffffffffff"},
		{"all ones v3", ones, 3, "ffffffff-ffff-3fff-bfff-ffffffffffff"},
		{"all zeros v0", zeros, 0, "00000000-0000-0000-8000-000000000000"},
		{"all zeros v15", zeros, 15, "00000000-0000-f000-8000-000000000000"},
		{"all zeros v5", zeros, 5, "00000000-0000-5000-8000-000000000000"},
		{"counting v8", []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}, 8,
			"00112233-4455-8677-8899-aabbccddeeff"},
		{"variant bits 01", []byte{1, 2, 3, 4, 5, 6, 0x07, 8, 0x40, 10, 11, 12, 13, 14, 15, 16}, 1,
			"01020304-0506-1708-800a-0b0c0d0e0f10"},
		{"variant bits 11", []byte{1, 2, 3, 4, 5, 6, 0xa7, 8, 0xc5, 10, 11, 12, 13, 14, 15, 16}, 4,
			"01020304-0506-4708-850a-0b0c0d0e0f10"},
		// A digest longer than 16 bytes is cut after its first 16.
		{"20 bytes", []byte{0xde, 0xad, 0xbe, 0xef, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 0xaa, 0xbb, 0xcc, 0xdd}, 5,
			"deadbeef-0102-5304-8506-0708090a0b0c"},
	}
	for _, c := range cases {
		got := uuid.NewHash(&recorder{digest: c.digest}, uuid.NameSpaceDNS, []byte("name"), c.version)
		if got != want(t, c.want) {
			t.Errorf("%s: got %s, want %s", c.name, text(got), c.want)
		}
	}
}

// Any hash of at least 16 bytes works: the UUID is the start of its sum over
// the namespace bytes followed by the data.
func TestNewHashOtherHashes(t *testing.T) {
	check(t, "sha256 v8", uuid.NewHash(sha256.New(), uuid.NameSpaceDNS, []byte("www.example.com"), 8), "5c146b14-3c52-8afd-938a-375d0df1fbf6")
	check(t, "sha512 v8", uuid.NewHash(sha512.New(), uuid.NameSpaceDNS, []byte("www.example.com"), 8), "94ee4ddb-9f36-8018-9ccf-86a4441691e0")

	space, data := uuid.NameSpaceURL, []byte("https://example.com/a?b=c")
	sum := sha256.Sum256(append(append([]byte{}, space[:]...), data...))
	var expected uuid.UUID
	copy(expected[:], sum[:16])
	expected[6] = expected[6]&0x0f | 0x70
	expected[8] = expected[8]&0x3f | 0x80
	if got := uuid.NewHash(sha256.New(), space, data, 7); got != expected {
		t.Errorf("sha256 v7: got %s, want %s", text(got), text(expected))
	}
}

// The hash is reset first, so what it held before does not count, then it is
// given the 16 namespace bytes followed by the data.
func TestNewHashResetsAndWrites(t *testing.T) {
	rec := &recorder{digest: make([]byte, 16)}
	rec.Write([]byte("left over from an earlier use"))
	data := []byte("python.org")
	uuid.NewHash(rec, uuid.NameSpaceDNS, data, 3)
	if rec.resets != 1 {
		t.Errorf("the hash was reset %d times, want 1", rec.resets)
	}
	fed := append(append([]byte{}, uuid.NameSpaceDNS[:]...), data...)
	if !bytes.Equal(rec.written, fed) {
		t.Errorf("the hash was given %x, want %x", rec.written, fed)
	}
	if !bytes.Equal(data, []byte("python.org")) {
		t.Errorf("the data was changed to %q", data)
	}

	rec = &recorder{digest: make([]byte, 16)}
	uuid.NewHash(rec, uuid.Max, nil, 3)
	if !bytes.Equal(rec.written, bytes.Repeat([]byte{0xff}, 16)) {
		t.Errorf("with no data the hash was given %x, want 16 bytes ff", rec.written)
	}

	// A real hash that already holds input gives the same UUID as a fresh one,
	// and afterwards holds the namespace and the data alone.
	var h hash.Hash = md5.New()
	h.Write([]byte("garbage"))
	check(t, "used md5", uuid.NewHash(h, uuid.NameSpaceDNS, []byte("python.org"), 3), "6fa459ea-ee8a-3ca4-894e-db77e160355e")
	if got := hex.EncodeToString(h.Sum(nil)); got != "6fa459eaee8a1ca4494edb77e160355e" {
		t.Errorf("md5 state after NewHash sums to %s, want 6fa459eaee8a1ca4494edb77e160355e", got)
	}
	h = sha1.New()
	h.Write([]byte("garbage"))
	check(t, "used sha1", uuid.NewHash(h, uuid.NameSpaceDNS, []byte("python.org"), 5), "886313e1-3b8a-5372-9b90-0c9aee199e5d")
	if got := hex.EncodeToString(h.Sum(nil)); got != "886313e13b8a53725b900c9aee199e5d94d841da" {
		t.Errorf("sha1 state after NewHash sums to %s, want 886313e13b8a53725b900c9aee199e5d94d841da", got)
	}
}

// One hash used for call after call gives each time what a fresh hash gives.
func TestNewHashSameHashRepeated(t *testing.T) {
	h := md5.New()
	check(t, "first", uuid.NewHash(h, uuid.NameSpaceDNS, []byte("python.org"), 3), "6fa459ea-ee8a-3ca4-894e-db77e160355e")
	check(t, "second, other namespace", uuid.NewHash(h, uuid.NameSpaceURL, []byte("python.org"), 3), "22fe6191-c161-3d86-a432-a81f343eda08")
	check(t, "third, empty name", uuid.NewHash(h, uuid.NameSpaceDNS, nil, 3), "c87ee674-4ddc-3efe-a74e-dfe25da5d7b3")
	check(t, "fourth, first again", uuid.NewHash(h, uuid.NameSpaceDNS, []byte("python.org"), 3), "6fa459ea-ee8a-3ca4-894e-db77e160355e")
	check(t, "fifth, other version", uuid.NewHash(h, uuid.NameSpaceDNS, []byte("python.org"), 15), "6fa459ea-ee8a-fca4-894e-db77e160355e")

	s := sha1.New()
	check(t, "sha1 first", uuid.NewHash(s, uuid.NameSpaceX500, []byte("python.org"), 5), "e9246a06-296f-5b50-be57-0519806c97e8")
	check(t, "sha1 second", uuid.NewHash(s, uuid.NameSpaceX500, []byte("python.org"), 5), "e9246a06-296f-5b50-be57-0519806c97e8")

	// Repeating NewMD5 and NewSHA1 gives the same value, and the name and the
	// namespace both count.
	a, b := uuid.NewMD5(uuid.NameSpaceOID, []byte("a")), uuid.NewMD5(uuid.NameSpaceOID, []byte("a"))
	if a != b {
		t.Errorf("NewMD5 twice: %s and %s", text(a), text(b))
	}
	check(t, "NewMD5 OID a", a, "a20740b4-71b5-3b90-852e-bdb859da9fdd")
	check(t, "NewMD5 X500 a", uuid.NewMD5(uuid.NameSpaceX500, []byte("a")), "501a4af4-b763-3357-87ea-eaac989f199d")
	c, d := uuid.NewSHA1(uuid.NameSpaceOID, []byte("a")), uuid.NewSHA1(uuid.NameSpaceOID, []byte("a"))
	if c != d {
		t.Errorf("NewSHA1 twice: %s and %s", text(c), text(d))
	}
	check(t, "NewSHA1 OID a", c, "d720e32d-4765-5177-b65b-42dd7f6e6445")
	check(t, "NewSHA1 X500 a", uuid.NewSHA1(uuid.NameSpaceX500, []byte("a")), "54a0a790-c611-5b5b-b50e-ff01490ecdfa")
}
