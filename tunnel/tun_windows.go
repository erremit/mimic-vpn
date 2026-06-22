package tunnel

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	// "golang.zx2c4.com/wireguard/tun"
	"github.com/songgao/water"
)

func CreateTUN(ipAddr string, tunName string) *water.Interface {
	config := water.Config{
		DeviceType: water.TUN,
		PlatformSpecificParams: water.PlatformSpecificParams{
			InterfaceName: tunName,
		},
	}

	iface, err := water.New(config)
	if err != nil {
		log.Fatal("Failed to create TUN: ", err)
	}

	execCmd("netsh", "interface", "ip", "set", "address", "name", "\"%v\"", "source=static", fmt.Sprintf("addr=%v", ipAddr), "255.255.255.0", "gateway=none")

	fmt.Println("Created interface: ", iface.Name())
	return iface
}

func execCmd(c string, args ...string) {
	cmd := exec.Command(c, args...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	err := cmd.Run()
	if err != nil {
		log.Fatalln("failed to exec command error:", err)
	}
}
