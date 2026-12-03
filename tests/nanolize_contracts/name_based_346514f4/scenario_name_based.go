//go:build nanolize

package namebased

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash/crc32"
	"hash/fnv"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

// show renders the 16 bytes of a UUID as plain hex, without the project's formatter.
func show(u uuid.UUID) string {
	return hex.EncodeToString(u[:])
}

// fixed is a hash that answers Sum with a digest given beforehand.
type fixed struct {
	digest []byte
}

func (f *fixed) Write(p []byte) (int, error) { return len(p), nil }
func (f *fixed) Sum(b []byte) []byte         { return append(b, f.digest...) }
func (f *fixed) Reset()                      {}
func (f *fixed) Size() int                   { return len(f.digest) }
func (f *fixed) BlockSize() int              { return 1 }

func init() {
	nanolize.Scenario("md5_dns_empty_name", func() string {
		return show(uuid.NewMD5(uuid.NameSpaceDNS, []byte{}))
	})
	nanolize.Scenario("sha1_url_nil_name", func() string {
		return show(uuid.NewSHA1(uuid.NameSpaceURL, nil))
	})
	nanolize.Scenario("md5_x500_distinguished_name", func() string {
		return show(uuid.NewMD5(uuid.NameSpaceX500, []byte("CN=John Smith,O=Example,C=US")))
	})
	nanolize.Scenario("sha1_oid_dotted_name", func() string {
		return show(uuid.NewSHA1(uuid.NameSpaceOID, []byte("1.3.6.1.4.1.343")))
	})
	nanolize.Scenario("sha1_url_name_with_nul_bytes", func() string {
		return show(uuid.NewSHA1(uuid.NameSpaceURL, []byte("a\x00b\x00\x00c")))
	})
	nanolize.Scenario("md5_dns_name_differing_in_case", func() string {
		return show(uuid.NewMD5(uuid.NameSpaceDNS, []byte("Example.COM"))) + " " +
			show(uuid.NewMD5(uuid.NameSpaceDNS, []byte("example.com")))
	})
	nanolize.Scenario("sha1_dns_name_of_one_megabyte", func() string {
		return show(uuid.NewSHA1(uuid.NameSpaceDNS, bytes.Repeat([]byte{0xa5}, 1<<20)))
	})
	nanolize.Scenario("md5_name_is_namespace_bytes", func() string {
		return show(uuid.NewMD5(uuid.NameSpaceDNS, uuid.NameSpaceDNS[:]))
	})
	nanolize.Scenario("sha1_nested_result_as_namespace", func() string {
		inner := uuid.NewSHA1(uuid.NameSpaceDNS, []byte("example.org"))
		return show(inner) + " " + show(uuid.NewSHA1(inner, []byte("child")))
	})
	nanolize.Scenario("md5_and_sha1_every_namespace_same_name", func() string {
		spaces := []struct {
			name  string
			space uuid.UUID
		}{
			{"dns", uuid.NameSpaceDNS}, {"url", uuid.NameSpaceURL}, {"oid", uuid.NameSpaceOID},
			{"x500", uuid.NameSpaceX500}, {"nil", uuid.Nil}, {"max", uuid.Max},
		}
		var lines []string
		for _, s := range spaces {
			lines = append(lines, s.name+" "+show(s.space)+" md5 "+show(uuid.NewMD5(s.space, []byte("name")))+
				" sha1 "+show(uuid.NewSHA1(s.space, []byte("name"))))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("md5_printed_forms", func() string {
		u := uuid.NewMD5(uuid.NameSpaceURL, []byte("https://example.com/"))
		return u.String() + " " + u.URN() + " " + u.Version().String() + " " + u.Variant().String()
	})
	nanolize.Scenario("sha1_printed_forms", func() string {
		u := uuid.NewSHA1(uuid.NameSpaceURL, []byte("https://example.com/"))
		return u.String() + " " + u.URN() + " " + u.Version().String() + " " + u.Variant().String()
	})
	nanolize.Scenario("newhash_sha256_every_version_0_to_16", func() string {
		var lines []string
		for v := 0; v <= 16; v++ {
			lines = append(lines, show(uuid.NewHash(sha256.New(), uuid.NameSpaceOID, []byte("versions"), v)))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("newhash_sha512_negative_version", func() string {
		return show(uuid.NewHash(sha512.New(), uuid.NameSpaceDNS, []byte("negative"), -3))
	})
	nanolize.Scenario("newhash_sha224_version_8", func() string {
		return show(uuid.NewHash(sha256.New224(), uuid.NameSpaceDNS, []byte("sha224"), 8))
	})
	nanolize.Scenario("newhash_fnv128a_sum_of_exactly_16_bytes", func() string {
		return show(uuid.NewHash(fnv.New128a(), uuid.NameSpaceDNS, []byte("fnv"), 8))
	})
	nanolize.Scenario("newhash_crc32_sum_of_4_bytes", func() string {
		return show(uuid.NewHash(crc32.NewIEEE(), uuid.NameSpaceDNS, []byte("python.org"), 4))
	})
	nanolize.Scenario("newhash_fnv64_sum_of_8_bytes", func() string {
		return show(uuid.NewHash(fnv.New64(), uuid.NameSpaceURL, []byte("short"), 6))
	})
	nanolize.Scenario("newhash_empty_sum", func() string {
		return show(uuid.NewHash(&fixed{}, uuid.NameSpaceDNS, []byte("nothing"), 9))
	})
	nanolize.Scenario("newhash_fixed_sum_of_15_bytes_all_ff", func() string {
		return show(uuid.NewHash(&fixed{digest: bytes.Repeat([]byte{0xff}, 15)}, uuid.Nil, nil, 2))
	})
	nanolize.Scenario("newhash_fixed_sum_of_17_bytes_all_ff", func() string {
		return show(uuid.NewHash(&fixed{digest: bytes.Repeat([]byte{0xff}, 17)}, uuid.Nil, nil, 2))
	})
	nanolize.Scenario("newhash_md5_used_before_then_three_calls", func() string {
		h := md5.New()
		h.Write([]byte("earlier input"))
		first := uuid.NewHash(h, uuid.NameSpaceDNS, []byte("one"), 3)
		second := uuid.NewHash(h, uuid.NameSpaceDNS, []byte("two"), 3)
		third := uuid.NewHash(h, uuid.NameSpaceDNS, []byte("one"), 3)
		return show(first) + " " + show(second) + " " + show(third)
	})
	nanolize.Scenario("newhash_sha1_state_left_in_hash", func() string {
		h := sha1.New()
		u := uuid.NewHash(h, uuid.NameSpaceX500, []byte("state"), 5)
		return show(u) + " " + hex.EncodeToString(h.Sum(nil))
	})
	nanolize.Scenario("newhash_md5_then_more_written_to_hash", func() string {
		h := md5.New()
		u := uuid.NewHash(h, uuid.NameSpaceDNS, []byte("pre"), 3)
		h.Write([]byte("fix"))
		return show(u) + " " + hex.EncodeToString(h.Sum(nil)) + " " + show(uuid.NewMD5(uuid.NameSpaceDNS, []byte("prefix")))
	})
}
