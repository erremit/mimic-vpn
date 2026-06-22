package tunnel

import (
	"fmt"
	"log"
	"mimic-vpn/encrypt"
	"net"

	"github.com/songgao/water"
)

const MaxPacketSize = 1500

type Tunnel struct {
	iface   *water.Interface
	conn    *net.UDPConn
	session *encrypt.Session
	remote  *net.UDPAddr
}

/*
func New(name, ipAddr, remoteAddr string, mtu int, key [32]byte) (tIface *Tunnel, err error) {

	laddr, err := net.ResolveUDPAddr("udp", ipAddr)
	if err != nil {
		return nil, fmt.Errorf("resolve local: %w", err)
	}
	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		return nil, fmt.Errorf("listen udp: %w", err)
	}

	raddr, err := net.ResolveUDPAddr("udp", remoteAddr)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("resolve remote: %w", err)
	}

	sess, err := encrypt.NewSession(key)
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &Tunnel{iface: tIface, conn: conn, session: sess, remote: raddr}, nil
}
*/

func New(iface *water.Interface, listenAddr, remoteAddr string, key [32]byte) (*Tunnel, error) {
	laddr, err := net.ResolveUDPAddr("udp", listenAddr)
	if err != nil {
		return nil, fmt.Errorf("resolve local: %w", err)
	}
	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		return nil, fmt.Errorf("listen udp: %w", err)
	}

	raddr, err := net.ResolveUDPAddr("udp", remoteAddr)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("resolve remote: %w", err)
	}

	sess, err := encrypt.NewSession(key)
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &Tunnel{iface: iface, conn: conn, session: sess, remote: raddr}, nil
}

// Run starts both directions. It blocks until an error occurs.
func (t *Tunnel) Run() error {
	errc := make(chan error, 2)
	go func() { errc <- t.TunToUDP() }()
	go func() { errc <- t.UDPToTun() }()
	return <-errc
}

func (t *Tunnel) TunToUDP() error {
	buf := make([]byte, MaxPacketSize)
	for {
		n, err := t.iface.Read(buf)
		if err != nil {
			return fmt.Errorf("Buf tuToUDP error: %w", err)
		}
		encrypted, err := t.session.Seal(buf[:n])
		if err != nil {
			log.Printf("Seal error: %v", err)
			continue
		}
		if _, err := t.conn.WriteToUDP(encrypted, t.remote); err != nil {
			return fmt.Errorf("write to udp error: %w", err)
		}
	}
}

func (t *Tunnel) UDPToTun() error {
	buf := make([]byte, MaxPacketSize+encrypt.NonceSize+encrypt.Overhead)
	for {
		n, addr, err := t.conn.ReadFromUDP(buf)
		if err != nil {
			return fmt.Errorf("Buf udpToTun error: %w", err)
		}
		plaintext, err := t.session.Open(buf[:n])
		if err != nil {
			log.Printf("Open error from %s: %v", addr, err)
			continue
		}
		if _, err := t.conn.Write(plaintext); err != nil {
			return fmt.Errorf("read from udp error: %w", err)
		}
	}
}
