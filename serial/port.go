package serial

import (
	"time"

	"go.bug.st/serial"
)

type SerialPort interface {
	Open() error
	Close() error
	Write(data []byte) (int, error)
	Read(buf []byte) (int, error)
	Flush() error
}

type serialPortImpl struct {
	portName string
	baudRate int
	port     serial.Port
}

func New(portName string, baudRate int) SerialPort {
	return &serialPortImpl{
		portName: portName,
		baudRate: baudRate,
	}
}

func ListPorts() ([]string, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, err
	}
	names := make([]string, len(ports))
	for i, p := range ports {
		names[i] = p
	}
	return names, nil
}

func (s *serialPortImpl) Open() error {
	mode := &serial.Mode{
		BaudRate: s.baudRate,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}
	port, err := serial.Open(s.portName, mode)
	if err != nil {
		return err
	}
	s.port = port
	return nil
}

func (s *serialPortImpl) Close() error {
	if s.port != nil {
		return s.port.Close()
	}
	return nil
}

func (s *serialPortImpl) Write(data []byte) (int, error) {
	return s.port.Write(data)
}

func (s *serialPortImpl) Read(buf []byte) (int, error) {
	s.port.SetReadTimeout(500 * time.Millisecond)
	return s.port.Read(buf)
}

func (s *serialPortImpl) Flush() error {
	return s.port.ResetInputBuffer()
}
