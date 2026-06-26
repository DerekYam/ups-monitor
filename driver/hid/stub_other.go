//go:build !windows

package hid

import "errors"

func OpenUPS() (Driver, error) {
	return nil, errors.New("HID UPS driver is only supported on Windows")
}
