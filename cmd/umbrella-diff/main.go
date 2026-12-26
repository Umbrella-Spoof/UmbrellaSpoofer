package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"

	"github.com/umbrella-hw/umbrella-diff/internal/snapshot"
)

func main() {
	host := flag.String("host", "local-workstation", "logical host label")
	flag.Parse()

	ouis := map[string]string{}
	if ifaces, err := net.Interfaces(); err == nil {
		for _, ifc := range ifaces {
			hw := ifc.HardwareAddr.String()
			if len(hw) >= 8 {
				ouis[ifc.Name] = hw[:8]
			}
		}
	}

	rec := snapshot.HostRecord{
		Hostname:   *host,
		BoardModel: "SMBIOS-ReadOnly-Audit",
		NicOuis:    ouis,
	}
	out, _ := json.MarshalIndent(rec, "", "  ")
	fmt.Println(string(out))
}
