package main

import (
	"flag"
	"log"
	"mimic-vpn/encrypt"
	"mimic-vpn/tunnel"
)

/*
type Forwarder struct {
	localConn *net.Conn
	connCache *cache.Cache
}
*/

/*
func (f *Forwarder) forward(iface *water.Interface, conn net.UDPConn) {
	packet := make([]byte, 1500)
	for {
		n, err := iface.Read(packet)
		if err != nil || n == 0 {
			continue
		}

		b := packet[:n]
		if !waterutil.IsIPv4(b) {
			continue
		}

		srcAddr, destAddr := netutil.GetAddr(b)
		if srcAddr == "" || destAddr == "" {
			continue
		}

		key := fmt.Sprintf("%v->%v", destAddr, srcAddr)
		v, ok := f.localConn.WriteToUDP(b, v.)
	}
}
*/

/*
	func StartServer(ipAddr string, tunName string) {
		iface := tun_linux.CreateTUNLinux(ipAddr, tunName)
		clientAddr, err := net.ResolveUDPAddr("udp", config.ClientAddr)
		if err != nil {
			log.Fatalln("failed to get udp socket: ", err)
		}

		conn, err := net.ListenUDP("udp", clientAddr)
		if err != nil {
			log.Fatalln("failed to to listen to udp: ", err)
		}

		defer conn.Close()
		log.Printf("mimic-vpn started on %v", config.ClientAddr)

		forwarder := &Forwarder{
			localConn: conn,
			connCache: cache.NewCache(30*time.Minute, 10*time.Minute),
		}
		go forwarder.forward(iface, conn)
	}
*/
func main() {
	tunAddr := flag.String("tun", "10.0.0.2", "TUN interface CIDR")
	listenAddr := flag.String("listen", "10.0.0.2:9794", "UDP listen address")
	remoteAddr := flag.String("remote", "91.109.134.128:9794", "Peer UDP address")
	flag.Parse()

	var key [encrypt.KeySize]byte
	copy(key[:], "ssdb1ge5s48bfs51dfa6vd4sd8t4gh2h")

	iface := tunnel.CreateTUN(*tunAddr, "tun0")
	log.Printf("TUN %s up with addr %s", iface.Name(), *tunAddr)

	tun, err := tunnel.New(iface, *listenAddr, *remoteAddr, key)
	if err != nil {
		log.Fatalf("tunnel: %v", err)
	}
	log.Printf("Listening on %s, remote %s", *listenAddr, *remoteAddr)

	if err := tun.Run(); err != nil {
		log.Fatalf("tunnel exited: %v", err)
	}
}
