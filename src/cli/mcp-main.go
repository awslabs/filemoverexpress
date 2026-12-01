//go:build ignore

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/awslabs/filemoverexpress/mcpserver"
)

func main() {
	transport := flag.String("transport", "stdio", "MCP transport type (stdio, streamable-http)")
	httpPort := flag.Uint("http-port", 8080, "HTTP port for streamable-http transport")
	httpAddress := flag.String("http-address", "127.0.0.1", "HTTP bind address for streamable-http transport")
	tlsCert := flag.String("tls-cert", "", "TLS certificate file (required for a non-loopback streamable-http bind)")
	tlsKey := flag.String("tls-key", "", "TLS key file (required for a non-loopback streamable-http bind)")
	flag.Parse()

	// The pre-shared key is read from the environment, not a flag, so it does not
	// leak via the process list. It is required for a non-loopback bind; clients
	// send it in the x-fme-key header.
	preSharedKey := strings.TrimSpace(os.Getenv("FME_MCP_PRESHARED_KEY"))

	if err := mcpserver.Run(*transport, mcpserver.StreamableHTTPConfig{
		Address:      *httpAddress,
		Port:         *httpPort,
		TLSCertFile:  *tlsCert,
		TLSKeyFile:   *tlsKey,
		PreSharedKey: preSharedKey,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "fme-mcp: %v\n", err)
		os.Exit(1)
	}
}
