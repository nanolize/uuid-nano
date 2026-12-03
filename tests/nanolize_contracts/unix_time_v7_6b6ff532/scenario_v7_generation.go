//go:build nanolize

package unix_time_v7_scenarios

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"nanolize"

	"github.com/google/uuid"
)

// constantReader gives the same byte for ever.
type constantReader struct{ b byte }

func (r constantReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = r.b
	}
	return len(p), nil
}

// brokenReader gives no byte and always the same error.
type brokenReader struct{ msg string }

func (r brokenReader) Read(p []byte) (int, error) { return 0, errors.New(r.msg) }

// shortThenBroken gives n bytes of 0x77 and then an error of its own.
type shortThenBroken struct{ left int }

func (r *shortThenBroken) Read(p []byte) (int, error) {
	if r.left == 0 {
		return 0, errors.New("source went away")
	}
	n := len(p)
	if n > r.left {
		n = r.left
	}
	for i := 0; i < n; i++ {
		p[i] = 0x77
	}
	r.left -= n
	return n, nil
}

func ordinal(u uuid.UUID) int64 {
	ms := int64(u[0])<<40 | int64(u[1])<<32 | int64(u[2])<<24 | int64(u[3])<<16 | int64(u[4])<<8 | int64(u[5])
	return ms<<12 + (int64(u[6]&0x0f)<<8 | int64(u[7]))
}

// show writes what of a UUID does not follow the clock: the time and the
// sequence are written as t and s, the version digit and the rest as they are.
func show(u uuid.UUID, err error) string {
	if err != nil {
		return fmt.Sprintf("uuid=%s error=%s", u.String(), err.Error())
	}
	s := u.String()
	return fmt.Sprintf("uuid=tttttttt-tttt-%csss%s version=%d variant=%s", s[14], s[18:], int(u.Version()), u.Variant().String())
}

func counting(from, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(from + i)
	}
	return b
}

func init() {
	nanolize.Scenario("from_reader_all_zero_bytes", func() string {
		return show(uuid.NewV7FromReader(constantReader{0x00}))
	})
	nanolize.Scenario("from_reader_all_ff_bytes", func() string {
		return show(uuid.NewV7FromReader(constantReader{0xff}))
	})
	nanolize.Scenario("from_reader_exactly_16_counting_bytes", func() string {
		r := bytes.NewReader(counting(0xc0, 16))
		out := show(uuid.NewV7FromReader(r))
		return fmt.Sprintf("%s unread=%d", out, r.Len())
	})
	nanolize.Scenario("from_reader_17_bytes_leaves_one", func() string {
		r := bytes.NewReader(counting(0x10, 17))
		out := show(uuid.NewV7FromReader(r))
		return fmt.Sprintf("%s unread=%d", out, r.Len())
	})
	nanolize.Scenario("from_reader_empty", func() string {
		return show(uuid.NewV7FromReader(bytes.NewReader(nil)))
	})
	nanolize.Scenario("from_reader_15_bytes", func() string {
		return show(uuid.NewV7FromReader(bytes.NewReader(counting(1, 15))))
	})
	nanolize.Scenario("from_reader_error_before_any_byte", func() string {
		return show(uuid.NewV7FromReader(brokenReader{"disk on fire"}))
	})
	nanolize.Scenario("from_reader_error_after_8_bytes", func() string {
		return show(uuid.NewV7FromReader(&shortThenBroken{left: 8}))
	})
	nanolize.Scenario("from_reader_one_byte_at_a_time", func() string {
		return show(uuid.NewV7FromReader(io.LimitReader(iotest1(counting(0x20, 16)), 16)))
	})
	nanolize.Scenario("from_reader_40_bytes_three_calls", func() string {
		r := bytes.NewReader(counting(0, 40))
		var lines []string
		var prev uuid.UUID
		for i := 0; i < 3; i++ {
			u, err := uuid.NewV7FromReader(r)
			line := show(u, err)
			if err == nil && i > 0 {
				line += fmt.Sprintf(" after_previous=%t", ordinal(u) > ordinal(prev))
			}
			lines = append(lines, fmt.Sprintf("%s unread=%d", line, r.Len()))
			prev = u
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("from_reader_success_after_failure", func() string {
		first := show(uuid.NewV7FromReader(bytes.NewReader(nil)))
		second := show(uuid.NewV7FromReader(constantReader{0x42}))
		return first + "\n" + second
	})
	nanolize.Scenario("from_reader_constant_reader_3000_calls", func() string {
		increasing, sameTail, version7 := 0, 0, 0
		var prev uuid.UUID
		for i := 0; i < 3000; i++ {
			u, err := uuid.NewV7FromReader(constantReader{0x5a})
			if err != nil {
				return "error=" + err.Error()
			}
			if i > 0 && ordinal(u) > ordinal(prev) && u.String() > prev.String() {
				increasing++
			}
			if bytes.Equal(u[8:], []byte{0x9a, 0x5a, 0x5a, 0x5a, 0x5a, 0x5a, 0x5a, 0x5a}) {
				sameTail++
			}
			if u.Version() == 7 {
				version7++
			}
			prev = u
		}
		return fmt.Sprintf("calls=3000 increasing_steps=%d tail_9a5a5a5a5a5a5a5a=%d version7=%d", increasing, sameTail, version7)
	})
	nanolize.Scenario("new_v7_first_call_of_process", func() string {
		before := time.Now().UnixMilli()
		u, err := uuid.NewV7()
		after := time.Now().UnixMilli()
		if err != nil {
			return "error=" + err.Error()
		}
		ms := ordinal(u) >> 12
		seq := ordinal(u) & 0xfff
		return fmt.Sprintf("version=%d variant=%s length=%d dashes=%t millis_between_before_and_after=%t sequence_at_most_3906=%t",
			int(u.Version()), u.Variant().String(), len(u.String()),
			strings.Count(u.String(), "-") == 4, ms >= before && ms <= after, seq <= 3906)
	})
	nanolize.Scenario("new_v7_5000_calls", func() string {
		increasing, version7, rfc := 0, 0, 0
		seen := map[uuid.UUID]bool{}
		var prev uuid.UUID
		for i := 0; i < 5000; i++ {
			u, err := uuid.NewV7()
			if err != nil {
				return "error=" + err.Error()
			}
			if i > 0 && ordinal(u) > ordinal(prev) && bytes.Compare(u[:], prev[:]) > 0 {
				increasing++
			}
			if u.Version() == 7 {
				version7++
			}
			if u.Variant() == uuid.RFC4122 {
				rfc++
			}
			seen[u] = true
			prev = u
		}
		return fmt.Sprintf("calls=5000 increasing_steps=%d version7=%d rfc4122=%d distinct=%d", increasing, version7, rfc, len(seen))
	})
	nanolize.Scenario("new_v7_alternating_with_from_reader", func() string {
		increasing := 0
		var prev uuid.UUID
		for i := 0; i < 2000; i++ {
			var u uuid.UUID
			var err error
			if i%2 == 0 {
				u, err = uuid.NewV7()
			} else {
				u, err = uuid.NewV7FromReader(constantReader{0x00})
			}
			if err != nil {
				return "error=" + err.Error()
			}
			if i > 0 && ordinal(u) > ordinal(prev) {
				increasing++
			}
			prev = u
		}
		return fmt.Sprintf("calls=2000 increasing_steps=%d", increasing)
	})
	nanolize.Scenario("new_v7_8_goroutines_1000_each", func() string {
		var mu sync.Mutex
		var all []int64
		failed := 0
		var wg sync.WaitGroup
		for w := 0; w < 8; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				local := make([]int64, 0, 1000)
				bad := 0
				for i := 0; i < 1000; i++ {
					u, err := uuid.NewV7()
					if err != nil || u.Version() != 7 {
						bad++
						continue
					}
					local = append(local, ordinal(u))
				}
				mu.Lock()
				all = append(all, local...)
				failed += bad
				mu.Unlock()
			}()
		}
		wg.Wait()
		sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
		distinct := 0
		for i := range all {
			if i == 0 || all[i] != all[i-1] {
				distinct++
			}
		}
		return fmt.Sprintf("made=%d failed=%d distinct_time_and_sequence=%d", len(all), failed, distinct)
	})
	nanolize.Scenario("new_v7_set_rand_constant_reader", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(constantReader{0xe7})
		first := show(uuid.NewV7())
		second := show(uuid.NewV7())
		return first + "\n" + second
	})
	nanolize.Scenario("new_v7_set_rand_failing_reader", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(brokenReader{"entropy exhausted"})
		failed := show(uuid.NewV7())
		uuid.SetRand(nil)
		u, err := uuid.NewV7()
		if err != nil {
			return failed + "\nafter_reset error=" + err.Error()
		}
		return fmt.Sprintf("%s\nafter_reset version=%d variant=%s", failed, int(u.Version()), u.Variant().String())
	})
	nanolize.Scenario("new_v7_set_rand_empty_reader", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(bytes.NewReader(nil))
		return show(uuid.NewV7())
	})
	nanolize.Scenario("new_v7_rand_pool_enabled_then_disabled", func() string {
		uuid.EnableRandPool()
		increasing, version7, rfc := 0, 0, 0
		seen := map[uuid.UUID]bool{}
		var prev uuid.UUID
		for i := 0; i < 100; i++ {
			if i == 50 {
				uuid.DisableRandPool()
			}
			u, err := uuid.NewV7()
			if err != nil {
				uuid.DisableRandPool()
				return "error=" + err.Error()
			}
			if i > 0 && ordinal(u) > ordinal(prev) {
				increasing++
			}
			if u.Version() == 7 {
				version7++
			}
			if u.Variant() == uuid.RFC4122 {
				rfc++
			}
			seen[u] = true
			prev = u
		}
		return fmt.Sprintf("calls=100 increasing_steps=%d version7=%d rfc4122=%d distinct=%d", increasing, version7, rfc, len(seen))
	})
}

// oneByteReader gives one byte a call.
type oneByteReader struct{ data []byte }

func (r *oneByteReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}
	p[0] = r.data[0]
	r.data = r.data[1:]
	return 1, nil
}

func iotest1(b []byte) io.Reader { return &oneByteReader{data: b} }
