package hid

import "ups-monitor/protocol"

// Driver represents a HID UPS reader.
// On Windows it uses setupapi + hid.dll syscalls.
type Driver interface {
	Open() error
	Close()
	Read() (*protocol.UPSStatus, error)
	Name() string
}
