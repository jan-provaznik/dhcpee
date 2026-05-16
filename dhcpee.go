// 2026 Jan Provaznik (jan@provaznik.pro)
//
// Inspired by the original go-dhclient example.

package main

import "os"
import "os/signal"
import "fmt"
import "net"
import "log/slog"

import "github.com/google/gopacket/layers"
import "github.com/digineo/go-dhclient"
import "github.com/vishvananda/netlink"

func main () {
	if 2 != len(os.Args) {
		fmt.Println("dhcpee [interface]")
		fmt.Println("... requests and assigns an address to interface")
		os.Exit(1)
	}

	iname := os.Args[1]

	ilink, err := netlink.LinkByName(iname)
	if err != nil {
		fmt.Println("Could not find interface")
		os.Exit(1)
	}

	err = netlink.LinkSetUp(ilink)
	if err != nil {
		fmt.Println("Could not bring up interface")
		os.Exit(1)
	}

	iface, err := net.InterfaceByName(iname)
	if err != nil {
		fmt.Println("Could not find interface")
		os.Exit(1)
	}

	binder := func (lease * dhclient.Lease) {
		address := & netlink.Addr {
			IPNet: & net.IPNet { lease.FixedAddress, lease.Netmask, },
			Broadcast: lease.Broadcast,
		}

		// Attempt to set address
		err = netlink.AddrReplace(ilink, address)
		if err != nil {
			fmt.Println("Could not assign address")
			os.Exit(1)
		}

		// Attempt to set MTU (if provided)
		mtu := int(lease.MTU)
		if mtu > 0 {
			err = netlink.LinkSetMTU(ilink, mtu)
			if err != nil {
				fmt.Println("Could not change mtu")
				os.Exit(1)
			}
		}

		// Terminate on success
		os.Exit(0)
	}

	logger := slog.New(slog.DiscardHandler)
	client := dhclient.Client {
		Iface: iface,
		Logger: logger,
		OnBound: binder,
	}

	// Configure requested parameters
	client.AddParamRequest(layers.DHCPOptSubnetMask)
	client.AddParamRequest(layers.DHCPOptInterfaceMTU)

	// Configure ethernet address of the interface as client identifier
	client.AddOption(layers.DHCPOptClientID,
		append([] byte { 0x01 }, iface.HardwareAddr ...))

	// The beacons are lit
	client.Start()
	defer client.Stop()

	// Keep running unless interrupted (or successful)
	watcher := make(chan os.Signal)
	signal.Notify(watcher, os.Interrupt)
	_ :<- watcher
}

