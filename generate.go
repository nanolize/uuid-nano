package uuid

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/binary"
	"hash"
	"io"
	"os"
	"time"
)

var (
	NameSpaceDNS  = MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	NameSpaceURL  = MustParse("6ba7b811-9dad-11d1-80b4-00c04fd430c8")
	NameSpaceOID  = MustParse("6ba7b812-9dad-11d1-80b4-00c04fd430c8")
	NameSpaceX500 = MustParse("6ba7b814-9dad-11d1-80b4-00c04fd430c8")
	Nil           UUID
	Max           = MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
)

// versioned sets the version field to the low four bits of version, and the RFC 4122 variant.
func (uuid UUID) versioned(version int) UUID {
	uuid[6] = uuid[6]&0x0f | byte(version<<4)
	uuid[8] = uuid[8]&0x3f | 0x80
	return uuid
}

func NewHash(h hash.Hash, space UUID, data []byte, version int) UUID {
	h.Reset()
	h.Write(space[:])
	h.Write(data)
	var uuid UUID
	copy(uuid[:], h.Sum(nil))
	return uuid.versioned(version)
}

func NewMD5(space UUID, data []byte) UUID { return NewHash(md5.New(), space, data, 3) }

func NewSHA1(space UUID, data []byte) UUID { return NewHash(sha1.New(), space, data, 5) }

func New() UUID { return Must(NewRandom()) }

func NewString() string { return New().String() }

func NewRandom() (UUID, error) {
	if !poolEnabled {
		return NewRandomFromReader(rander)
	}
	poolMu.Lock()
	defer poolMu.Unlock()
	if poolPos == len(pool) {
		if _, err := io.ReadFull(rander, pool[:]); err != nil {
			return Nil, err
		}
		poolPos = 0
	}
	var uuid UUID
	poolPos += copy(uuid[:], pool[poolPos:])
	return uuid.versioned(4), nil
}

func NewRandomFromReader(r io.Reader) (UUID, error) {
	var uuid UUID
	if _, err := io.ReadFull(r, uuid[:]); err != nil {
		return Nil, err
	}
	return uuid.versioned(4), nil
}

// timeUUID lays out head (the first eight bytes, version included), the clock sequence and the node ID.
func timeUUID(head uint64, seq uint16) (uuid UUID) {
	binary.BigEndian.PutUint64(uuid[:], head)
	binary.BigEndian.PutUint16(uuid[8:], seq)
	id := node()
	copy(uuid[10:], id[:])
	return
}

func NewUUID() (UUID, error) {
	now, seq, err := GetTime()
	t := uint64(now)
	return timeUUID(t<<32|t>>32&0xffff<<16|0x1000|t>>48&0xfff, seq), err
}

func newV6(now Time, seq uint16, err error) (UUID, error) {
	t := uint64(now)
	return timeUUID(t>>12<<16|0x6000|t&0xfff, seq), err
}

func NewV6() (UUID, error) { return newV6(GetTime()) }

// NewV6WithTime does not take timeMu.
func NewV6WithTime(customTime *time.Time) (UUID, error) { return newV6(getTime(customTime)) }

func newV7(uuid UUID, err error) (UUID, error) {
	if err != nil {
		return uuid, err
	}
	timeMu.Lock()
	defer timeMu.Unlock()
	nano := timeNow().UnixNano()
	// milliseconds<<12 + sequence, kept strictly increasing
	now := nano/1e6<<12 + nano%1e6>>8
	if now <= lastV7time {
		now = lastV7time + 1
	}
	lastV7time = now
	binary.BigEndian.PutUint64(uuid[:], uint64(now>>12<<16|0x7000|now&0xfff))
	return uuid, nil
}

func NewV7() (UUID, error) { return newV7(NewRandom()) }

func NewV7FromReader(r io.Reader) (UUID, error) { return newV7(NewRandomFromReader(r)) }

type Domain byte

const (
	Person = Domain(0)
	Group  = Domain(1)
	Org    = Domain(2)
)

func NewDCESecurity(domain Domain, id uint32) (UUID, error) {
	uuid, err := NewUUID()
	uuid[6] = uuid[6]&0x0f | 0x20
	uuid[9] = byte(domain)
	binary.BigEndian.PutUint32(uuid[:], id)
	return uuid, err
}

func NewDCEPerson() (UUID, error) { return NewDCESecurity(Person, uint32(os.Getuid())) }

func NewDCEGroup() (UUID, error) { return NewDCESecurity(Group, uint32(os.Getgid())) }

func (uuid UUID) Domain() Domain { return Domain(uuid[9]) }

func (uuid UUID) ID() uint32 { return binary.BigEndian.Uint32(uuid[:]) }

func (d Domain) String() string { return enumName(byte(d), "Domain", "Person", "Group", "Org") }
