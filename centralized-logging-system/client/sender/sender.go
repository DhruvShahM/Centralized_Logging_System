package sender

import (
	"net"
)

// Sender interface for sending logs
type Sender interface {
	Send(data []byte) error
	Close() error
}

// TCPSender sends logs over TCP
type TCPSender struct {
	conn net.Conn
}

// UDPSender sends logs over UDP
type UDPSender struct {
	conn net.Conn
}

func NewTCPSender(address string) (*TCPSender, error) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return nil, err
	}
	return &TCPSender{conn: conn}, nil
}

func (s *TCPSender) Send(data []byte) error {
	_, err := s.conn.Write(append(data, '\n')) // Append newline for delimiter
	return err
}

func (s *TCPSender) Close() error {
	return s.conn.Close()
}

func NewUDPSender(address string) (*UDPSender, error) {
	conn, err := net.Dial("udp", address)
	if err != nil {
		return nil, err
	}
	return &UDPSender{conn: conn}, nil
}

func (s *UDPSender) Send(data []byte) error {
	_, err := s.conn.Write(data)
	return err
}

func (s *UDPSender) Close() error {
	return s.conn.Close()
}
