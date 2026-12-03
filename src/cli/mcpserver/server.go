package mcpserver

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// pskHeader is the request header an MCP client must send to authenticate to
	// a non-loopback streamable-http endpoint. It matches the daemon's header.
	pskHeader = "x-fme-key"
	// pskEnvVar is the environment variable the streamable-http transport reads
	// the pre-shared key from. It is read from the environment rather than a flag
	// so the secret does not leak via the process list.
	pskEnvVar = "FME_MCP_PRESHARED_KEY"
	// minPreSharedKeyLength is the shortest key accepted for a non-loopback bind,
	// so the network-reachable endpoint is not guarded by a guessable key.
	minPreSharedKeyLength = 32
)

// StreamableHTTPConfig holds the bind and security settings for the
// streamable-http transport.
type StreamableHTTPConfig struct {
	Address      string
	Port         uint
	TLSCertFile  string
	TLSKeyFile   string
	PreSharedKey string
}

// isLoopbackBind reports whether the bind address is loopback-only (trusted
// local). An empty address is NOT loopback - Go would bind it to all interfaces.
func isLoopbackBind(address string) bool {
	address = strings.TrimSpace(address)
	if strings.EqualFold(address, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(address)
	return err == nil && addr.IsLoopback()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// validateStreamableHTTP enforces the transport's security model. Loopback is
// trusted, so it needs no TLS; a non-loopback bind must provide BOTH TLS (cert +
// key) AND a pre-shared key of at least minPreSharedKeyLength characters,
// mirroring the daemon's remote-mode gate. TLS only encrypts; the key is what
// authenticates the caller to the privileged tool surface (browse S3, start and
// cancel transfers). A key configured for a loopback bind is still enforced
// (useAuth) rather than silently ignored. Returns whether TLS and auth apply, or
// a fail-closed error.
func validateStreamableHTTP(c StreamableHTTPConfig) (useTLS, useAuth bool, err error) {
	key := strings.TrimSpace(c.PreSharedKey)
	useAuth = key != ""

	if isLoopbackBind(c.Address) {
		return false, useAuth, nil
	}
	if strings.TrimSpace(c.TLSCertFile) == "" || strings.TrimSpace(c.TLSKeyFile) == "" {
		return false, false, fmt.Errorf(
			"non-loopback bind %q requires TLS: provide --tls-cert and --tls-key (loopback needs neither)",
			c.Address,
		)
	}
	if !fileExists(c.TLSCertFile) {
		return false, false, fmt.Errorf("TLS certificate file not found: %s", c.TLSCertFile)
	}
	if !fileExists(c.TLSKeyFile) {
		return false, false, fmt.Errorf("TLS key file not found: %s", c.TLSKeyFile)
	}
	if !useAuth {
		return false, false, fmt.Errorf(
			"non-loopback bind %q requires a pre-shared key: set %s (sent in the %s header)",
			c.Address, pskEnvVar, pskHeader,
		)
	}
	if len(key) < minPreSharedKeyLength {
		return false, false, fmt.Errorf(
			"the pre-shared key in %s must be at least %d characters for a non-loopback bind",
			pskEnvVar, minPreSharedKeyLength,
		)
	}
	return true, true, nil
}

// requirePSK rejects any request whose pskHeader does not match the configured
// pre-shared key. Both sides are SHA-256 hashed before the constant-time compare
// so neither the comparison time nor an early length-mismatch reveals the key
// length.
func requirePSK(next http.Handler, preSharedKey string) http.Handler {
	want := sha256.Sum256([]byte(strings.TrimSpace(preSharedKey)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := sha256.Sum256([]byte(r.Header.Get(pskHeader)))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Run initializes the MCP server and blocks on the selected transport.
func Run(transport string, httpCfg StreamableHTTPConfig) error {
	cm := NewClientManager()
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "filemoverexpress",
		Version: "1.0.0",
	}, nil)
	registerTools(server, cm)

	switch transport {
	case "stdio":
		return server.Run(context.Background(), &mcp.StdioTransport{})
	case "streamable-http":
		useTLS, useAuth, err := validateStreamableHTTP(httpCfg)
		if err != nil {
			return err
		}
		var handler http.Handler = mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
			return server
		}, nil)
		if useAuth {
			handler = requirePSK(handler, httpCfg.PreSharedKey)
		}
		srv := &http.Server{
			Addr:              fmt.Sprintf("%s:%d", httpCfg.Address, httpCfg.Port),
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
		}
		if useTLS {
			return srv.ListenAndServeTLS(httpCfg.TLSCertFile, httpCfg.TLSKeyFile)
		}
		return srv.ListenAndServe()
	default:
		return fmt.Errorf("unsupported transport: %s (supported: stdio, streamable-http)", transport)
	}
}

// registerTools registers all 9 MCP tools on the server.
func registerTools(server *mcp.Server, cm *ClientManager) {
	mcp.AddTool(server, &mcp.Tool{Name: ToolFmeConnect, Description: DescFmeConnect}, fmeConnectHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolFmeListJobs, Description: DescFmeListJobs}, listJobsHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolBrowseLocalFolder, Description: DescBrowseLocalFolder}, browseLocalFolderHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolBrowseS3Prefix, Description: DescBrowseS3Prefix}, browseS3PrefixHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolStartUpload, Description: DescStartUpload}, startUploadHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolStartDownload, Description: DescStartDownload}, startDownloadHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolPauseJob, Description: DescPauseJob}, pauseJobHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolResumeJob, Description: DescResumeJob}, resumeJobHandler(cm))
	mcp.AddTool(server, &mcp.Tool{Name: ToolCancelJob, Description: DescCancelJob}, cancelJobHandler(cm))
}
