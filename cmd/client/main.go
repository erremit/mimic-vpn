package main

import (
	"flag"
	"log"
	"mimic-vpn/encrypt"
	"mimic-vpn/tunnel"
)

func main() {
	tunAddr := flag.String("tun", "10.0.0.1", "TUN interface CIDR")
	listenAddr := flag.String("listen", ":9794", "UDP listen address")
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
