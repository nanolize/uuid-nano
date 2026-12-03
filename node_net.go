//go:build !js

package uuid

import "net"

var interfaces []net.Interface

// getHardwareInterface returns the name and hardware address of the interface called name, or of the first usable one for "".
func getHardwareInterface(name string) (string, []byte) {
	if interfaces == nil {
		interfaces, _ = net.Interfaces()
	}
	for _, i := range interfaces {
		if len(i.HardwareAddr) >= 6 && (name == "" || name == i.Name) {
			return i.Name, i.HardwareAddr
		}
	}
	return "", nil
}
