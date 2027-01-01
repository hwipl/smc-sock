package cmd

import (
	"bufio"
	"fmt"
	"log"

	"github.com/hwipl/smc-go/pkg/socket"
)

// RunClient runs the program as a client
func RunClient(address string) string {
	// connect via smc
	conn, err := socket.Dial(address)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	fmt.Printf("Connected to server\n")

	// sent text, read reply an
	text := *text + "\n"
	n, err := fmt.Fprint(conn, text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Sent %d bytes to server: %s", n, text[:n])
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Read %d bytes from server: %s", len(reply), reply)
	return reply
}
