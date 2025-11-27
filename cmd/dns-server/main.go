package main

import (
	"fmt"
	"gordns/internal/dns"
	"net"
	"os"
)

const bufferSize = 1024
const port = ":8053"

func main() {
	conn, err := net.ListenPacket("udp", port)
	if err != nil {
		fmt.Printf("Error listening on UDP port %s: %v\n", port, err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("UDP listener started on %s. Waiting for packets...\n", conn.LocalAddr().String())

	buffer := make([]byte, bufferSize)

	for {
		n, addr, err := conn.ReadFrom(buffer)
		if err != nil {
			fmt.Printf("Error reading from connection: %v\n", err)
			continue
		}

		receivedData := buffer[:n]

		fmt.Printf("\nPacket received from: %s\n", addr.String())
		fmt.Printf("Bytes received: %d\n", n)
		fmt.Printf("Hex Data: %x\n", receivedData)

		message, err := dns.ParseMessageFromBytes(receivedData)
		if err != nil {
			fmt.Printf("Error parsing message: %v\n", err)
			panic("Error creating header")
		}

		message.PrettyPrint()
	}
}
