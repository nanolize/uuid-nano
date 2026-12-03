package uuid

import (
	"encoding/binary"
	"sync"
	"time"
)

type Time int64

// g1582ns100 is the Unix epoch as a Time.
const g1582ns100 = 122192928000000000

var (
	timeMu     sync.Mutex // guards lasttime, clockSeq and lastV7time
	lasttime   uint64
	clockSeq   uint16 // 14 bits with 0x8000 set; 0 until first use
	lastV7time int64
	timeNow    = time.Now

	nodeMu sync.Mutex // guards ifname and nodeID
	ifname string
	nodeID [6]byte
)

func (t Time) UnixTime() (sec, nsec int64) {
	t -= g1582ns100
	return int64(t / 1e7), int64(t % 1e7 * 100)
}

func GetTime() (Time, uint16, error) {
	timeMu.Lock()
	defer timeMu.Unlock()
	return getTime(nil)
}

func getTime(customTime *time.Time) (Time, uint16, error) {
	if customTime == nil {
		t := timeNow()
		customTime = &t
	}
	now := uint64(customTime.UnixNano()/100) + g1582ns100
	if clockSequence(); now <= lasttime {
		clockSeq = (clockSeq+1)&0x3fff | 0x8000
	}
	lasttime = now
	return Time(now), clockSeq, nil
}

func ClockSequence() int {
	timeMu.Lock()
	defer timeMu.Unlock()
	return clockSequence()
}

func clockSequence() int {
	if clockSeq == 0 {
		setClockSequence(-1)
	}
	return int(clockSeq & 0x3fff)
}

func SetClockSequence(seq int) {
	timeMu.Lock()
	defer timeMu.Unlock()
	setClockSequence(seq)
}

func setClockSequence(seq int) {
	if seq == -1 {
		var b [2]byte
		randomBits(b[:])
		seq = int(binary.BigEndian.Uint16(b[:]))
	}
	old := clockSeq
	clockSeq = uint16(seq&0x3fff) | 0x8000
	if old != clockSeq {
		lasttime = 0
	}
}

func (uuid UUID) Time() Time {
	head := binary.BigEndian.Uint64(uuid[:])
	switch uuid.Version() {
	case 6:
		return Time(head>>16<<12 | head&0xfff)
	case 7:
		return Time(head>>16*10000 + g1582ns100)
	}
	return Time(head>>32 | head>>16&0xffff<<32 | head&0xfff<<48)
}

func (uuid UUID) ClockSequence() int { return int(binary.BigEndian.Uint16(uuid[8:]) & 0x3fff) }

func NodeInterface() string {
	nodeMu.Lock()
	defer nodeMu.Unlock()
	return ifname
}

func SetNodeInterface(name string) bool {
	nodeMu.Lock()
	defer nodeMu.Unlock()
	return setNodeInterface(name)
}

func setNodeInterface(name string) bool {
	iname, addr := getHardwareInterface(name)
	switch {
	case iname != "" && addr != nil:
		ifname = iname
		copy(nodeID[:], addr)
	case name == "":
		ifname = "random" // set first: it stays when the random source panics
		randomBits(nodeID[:])
	default:
		return false
	}
	return true
}

// node returns the node ID, choosing one first when none is set.
func node() [6]byte {
	nodeMu.Lock()
	defer nodeMu.Unlock()
	if nodeID == [6]byte{} {
		setNodeInterface("")
	}
	return nodeID
}

func NodeID() []byte {
	id := node()
	return id[:]
}

func SetNodeID(id []byte) bool {
	if len(id) < 6 {
		return false
	}
	nodeMu.Lock()
	defer nodeMu.Unlock()
	copy(nodeID[:], id)
	ifname = "user"
	return true
}

func (uuid UUID) NodeID() []byte { return append(make([]byte, 0, 6), uuid[10:]...) }
