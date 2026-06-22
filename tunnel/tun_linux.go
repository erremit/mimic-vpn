package tunnel

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/songgao/water"
)

func CreateTUN(ipAddr string, tunName string) *water.Interface {
	config := water.Config{
		DeviceType: water.TUN,
		PlatformSpecificParams: water.PlatformSpecificParams{
			Name: tunName,
		},
	}

	iface, err := water.New(config)
	if err != nil {
		log.Fatal("Failed to create TUN: ", err)
	}

	execCmd("/sbin/ip", "link", "set", "dev", iface.Name(), "mtu", "1500")
	execCmd("/sbin/ip", "addr", "add", fmt.Sprintf("%s/24", ipAddr), "dev", iface.Name())
	execCmd("/sbin/ip", "link", "set", "dev", iface.Name(), "up")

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
		log.Fatalln("failed to exec /sbin/ip error:", err)
	}
}
