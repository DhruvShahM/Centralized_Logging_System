package receiver

import (
	"bufio"
	"log"
	"net"
)

// Receiver interface for listening to logs
type Receiver interface {
	Start(out chan<- []byte) error
	Close() error
}

// TCPReceiver listens for logs over TCP
type TCPReceiver struct {
	listener net.Listener
	port     string
}

// UDPReceiver listens for logs over UDP
type UDPReceiver struct {
	conn *net.UDPConn
	port string
}

func NewTCPReceiver(port string) *TCPReceiver {
	return &TCPReceiver{port: port}
}

func (r *TCPReceiver) Start(out chan<- []byte) error {
	l, err := net.Listen("tcp", ":"+r.port)
	if err != nil {
		return err
	}
	r.listener = l
	log.Printf("TCP Receiver listening on port %s", r.port)

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				log.Printf("Error accepting TCP connection: %v", err)
				continue
			}
			go handleTCPConnection(conn, out)
		}
	}()
	return nil
}

func handleTCPConnection(conn net.Conn, out chan<- []byte) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		data := make([]byte, len(scanner.Bytes()))
		copy(data, scanner.Bytes())
		out <- data
	}
}

func (r *TCPReceiver) Close() error {
	if r.listener != nil {
		return r.listener.Close()
	}
	return nil
}

func NewUDPReceiver(port string) *UDPReceiver {
	return &UDPReceiver{port: port}
}

func (r *UDPReceiver) Start(out chan<- []byte) error {
	addr, err := net.ResolveUDPAddr("udp", ":"+r.port)
	if err != nil {
		return err
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	r.conn = conn
	log.Printf("UDP Receiver listening on port %s", r.port)

	go func() {
		buf := make([]byte, 4096)
		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				log.Printf("Error reading from UDP: %v", err)
				continue
			}
			data := make([]byte, n)
			copy(data, buf[:n])
			out <- data
		}
	}()
	return nil
}

func (r *UDPReceiver) Close() error {
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}
