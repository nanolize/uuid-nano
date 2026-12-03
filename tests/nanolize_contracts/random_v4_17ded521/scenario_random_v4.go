//go:build nanolize

package randomv4

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

// ramp returns n bytes, the i-th being byte((start + 7*i) % 251): the 16
// bytes at one offset differ from the 16 bytes at any other offset below 4016.
func ramp(start, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte((start + 7*i) % 251)
	}
	return b
}

// show writes one result of NewRandom or NewRandomFromReader as a line.
func show(u uuid.UUID, err error) string {
	if err != nil {
		return fmt.Sprintf("uuid=%s version=%d variant=%s err=%q\n", u, u.Version(), u.Variant(), err.Error())
	}
	return fmt.Sprintf("uuid=%s version=%d variant=%s err=nil\n", u, u.Version(), u.Variant())
}

// caught runs f and writes what it returned or what it panicked with.
func caught(f func() string) (out string) {
	defer func() {
		if v := recover(); v != nil {
			if err, ok := v.(error); ok {
				out = fmt.Sprintf("panic error=%q\n", err.Error())
				return
			}
			out = fmt.Sprintf("panic value=%v\n", v)
		}
	}()
	return "returned " + f() + "\n"
}

// tally is a source that counts the bytes it gave.
type tally struct {
	data  []byte
	given int
}

func (s *tally) Read(p []byte) (int, error) {
	if s.given == len(s.data) {
		return 0, io.EOF
	}
	n := copy(p, s.data[s.given:])
	s.given += n
	return n, nil
}

// broken fails every read.
type broken struct{ msg string }

func (b broken) Read(p []byte) (int, error) { return 0, errors.New(b.msg) }

func init() {
	nanolize.Scenario("reader_ramp_16_bytes", func() string {
		return show(uuid.NewRandomFromReader(bytes.NewReader(ramp(7, 16))))
	})

	nanolize.Scenario("reader_text_then_exhausted", func() string {
		r := strings.NewReader("abcdefghijklmnopqrstuvwxyz0123456789")
		var b strings.Builder
		for i := 0; i < 4; i++ {
			b.WriteString(show(uuid.NewRandomFromReader(r)))
			fmt.Fprintf(&b, "left=%d\n", r.Len())
		}
		return b.String()
	})

	nanolize.Scenario("reader_empty", func() string {
		return show(uuid.NewRandomFromReader(strings.NewReader("")))
	})

	nanolize.Scenario("reader_17_bytes_twice", func() string {
		r := bytes.NewReader(ramp(200, 17))
		return show(uuid.NewRandomFromReader(r)) + show(uuid.NewRandomFromReader(r))
	})

	nanolize.Scenario("reader_broken", func() string {
		return show(uuid.NewRandomFromReader(broken{"disk on fire"}))
	})

	nanolize.Scenario("reader_high_bits_in_bytes_6_and_8", func() string {
		var b strings.Builder
		for _, v := range []byte{0x00, 0x0f, 0x3f, 0x40, 0x7f, 0x80, 0xbf, 0xc0, 0xf0, 0xff} {
			in := make([]byte, 16)
			in[6], in[8] = v, v
			b.WriteString(show(uuid.NewRandomFromReader(bytes.NewReader(in))))
		}
		return b.String()
	})

	nanolize.Scenario("source_set_then_new_newstring_newrandom", func() string {
		defer uuid.SetRand(nil)
		src := &tally{data: ramp(1, 50)}
		uuid.SetRand(src)
		var b strings.Builder
		b.WriteString(caught(func() string { return uuid.New().String() }))
		fmt.Fprintf(&b, "given=%d\n", src.given)
		b.WriteString(caught(func() string { return uuid.NewString() }))
		fmt.Fprintf(&b, "given=%d\n", src.given)
		b.WriteString(show(uuid.NewRandom()))
		fmt.Fprintf(&b, "given=%d\n", src.given)
		// Two bytes are left.
		b.WriteString(show(uuid.NewRandom()))
		fmt.Fprintf(&b, "given=%d\n", src.given)
		b.WriteString(caught(func() string { return uuid.New().String() }))
		b.WriteString(caught(func() string { return uuid.NewString() }))
		return b.String()
	})

	nanolize.Scenario("source_broken_new_and_newstring", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(broken{"no entropy today"})
		var b strings.Builder
		b.WriteString(show(uuid.NewRandom()))
		b.WriteString(caught(func() string { return uuid.New().String() }))
		b.WriteString(caught(func() string { return uuid.NewString() }))
		return b.String()
	})

	nanolize.Scenario("source_broken_then_default_restored", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(broken{"gone"})
		var b strings.Builder
		b.WriteString(show(uuid.NewRandom()))
		uuid.SetRand(nil)
		u, err := uuid.NewRandom()
		fmt.Fprintf(&b, "default: version=%d variant=%s nil=%t err=%v\n", u.Version(), u.Variant(), u == uuid.Nil, err)
		s := caught(func() string { return fmt.Sprint(len(uuid.NewString())) })
		b.WriteString("default NewString length: " + s)
		return b.String()
	})

	nanolize.Scenario("pool_seventeen_uuids_from_512_bytes", func() string {
		defer uuid.SetRand(nil)
		defer uuid.DisableRandPool()
		src := &tally{data: ramp(5, 512)}
		uuid.SetRand(src)
		uuid.EnableRandPool()
		var b strings.Builder
		for i := 0; i < 17; i++ {
			b.WriteString(show(uuid.NewRandom()))
			fmt.Fprintf(&b, "given=%d\n", src.given)
		}
		return b.String()
	})

	nanolize.Scenario("pool_keeps_its_bytes_when_source_changes", func() string {
		defer uuid.SetRand(nil)
		defer uuid.DisableRandPool()
		first := &tally{data: ramp(0, 256)}
		second := &tally{data: bytes.Repeat([]byte{0xee}, 256)}
		uuid.SetRand(first)
		uuid.EnableRandPool()
		var b strings.Builder
		b.WriteString(show(uuid.NewRandom()))
		uuid.SetRand(second)
		for i := 0; i < 16; i++ {
			b.WriteString(show(uuid.NewRandom()))
			fmt.Fprintf(&b, "first=%d second=%d\n", first.given, second.given)
		}
		return b.String()
	})

	nanolize.Scenario("pool_refill_fails_then_succeeds", func() string {
		defer uuid.SetRand(nil)
		defer uuid.DisableRandPool()
		uuid.EnableRandPool()
		var b strings.Builder
		short := &tally{data: ramp(9, 100)}
		uuid.SetRand(short)
		b.WriteString(show(uuid.NewRandom()))
		fmt.Fprintf(&b, "short given=%d\n", short.given)
		b.WriteString(show(uuid.NewRandom()))
		b.WriteString(caught(func() string { return uuid.New().String() }))
		b.WriteString(caught(func() string { return uuid.NewString() }))
		uuid.SetRand(broken{"refill refused"})
		b.WriteString(show(uuid.NewRandom()))
		b.WriteString(caught(func() string { return uuid.New().String() }))
		full := &tally{data: ramp(30, 256)}
		uuid.SetRand(full)
		b.WriteString(show(uuid.NewRandom()))
		b.WriteString(caught(func() string { return uuid.NewString() }))
		fmt.Fprintf(&b, "full given=%d\n", full.given)
		return b.String()
	})

	nanolize.Scenario("pool_disabled_midway_then_enabled_again", func() string {
		defer uuid.SetRand(nil)
		defer uuid.DisableRandPool()
		src := &tally{data: ramp(2, 1024)}
		uuid.SetRand(src)
		var b strings.Builder
		step := func(what string) {
			b.WriteString(what + ": " + show(uuid.NewRandom()))
			fmt.Fprintf(&b, "given=%d\n", src.given)
		}
		step("pool off")
		uuid.EnableRandPool()
		step("pool on")
		step("pool on")
		uuid.DisableRandPool()
		step("pool off")
		uuid.DisableRandPool()
		step("pool off twice")
		uuid.EnableRandPool()
		uuid.EnableRandPool()
		step("pool on twice")
		step("pool on twice")
		return b.String()
	})
}
