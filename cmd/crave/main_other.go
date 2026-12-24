//go:build !windows

// CRAVE on anything that is not Windows: it runs as a local server, which is
// how the game is developed and how the release is checked without a display.
package main

import (
	"fmt"
	"net"
	"net/http"
	"os"

	"crave/internal/server"
	"crave/internal/ui"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "version", "--version", "-v":
			fmt.Println("CRAVE " + server.BuildVersion)
			return
		case "selftest", "--selftest":
			os.Exit(server.RunSelfTest())
		case "relaytest", "--relaytest":
			os.Exit(server.RunRelayTest())
		case "dumpassets":
			if len(args) < 2 {
				fmt.Println("usage: crave dumpassets <dir>")
				os.Exit(2)
			}
			if err := ui.DumpAssets(args[1]); err != nil {
				fmt.Println("ERR", err)
				os.Exit(1)
			}
			fmt.Println("ASSETS OK", args[1])
			return
		}
	}
	app := server.NewApp(bootLogPath())
	ln, err := net.Listen("tcp", "127.0.0.1:8799")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("http://" + ln.Addr().String() + "/")
	http.Serve(ln, app.Handler())
}
