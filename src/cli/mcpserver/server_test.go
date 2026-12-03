package mcpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRun_UnsupportedTransport_Websocket validates that Run returns an error
// immediately when given "websocket" as the transport value, and the error
// message includes the unsupported value and lists supported transports.
// **Validates: Requirements 2.4, 2.5**
func TestRun_UnsupportedTransport_Websocket(t *testing.T) {
	err := Run("websocket", StreamableHTTPConfig{Address: "127.0.0.1", Port: 8080})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported transport")
	assert.Contains(t, err.Error(), "websocket")
	assert.Contains(t, err.Error(), "stdio")
	assert.Contains(t, err.Error(), "streamable-http")
}

// TestRun_UnsupportedTransport_EmptyString validates that Run returns an error
// when transport is an empty string.
// **Validates: Requirements 2.4, 2.5**
func TestRun_UnsupportedTransport_EmptyString(t *testing.T) {
	err := Run("", StreamableHTTPConfig{Address: "127.0.0.1", Port: 8080})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported transport")
}

// TestRegisterTools_Registers9Tools validates that registerTools registers
// exactly 9 tools on the MCP server by connecting an in-memory client and
// listing the available tools.
// **Validates: Requirements 7.1**
func TestRegisterTools_Registers9Tools(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "v0.0.1"}, nil)
	cm := &ClientManager{} // empty manager, just for registration
	registerTools(server, cm)

	// Connect a client to verify tools are registered
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	t1, t2 := mcp.NewInMemoryTransports()

	// Server must connect before client
	_, err := server.Connect(context.Background(), t1, nil)
	require.NoError(t, err)

	session, err := client.Connect(context.Background(), t2, nil)
	require.NoError(t, err)
	defer session.Close()

	// List tools via the iterator
	var tools []*mcp.Tool
	for tool, err := range session.Tools(context.Background(), nil) {
		require.NoError(t, err)
		tools = append(tools, tool)
	}
	assert.Len(t, tools, 9)
}

// TestValidateStreamableHTTP covers the transport security model: loopback needs
// nothing; a non-loopback bind fails closed unless both TLS (cert + key) and a
// pre-shared key are provided.
func TestValidateStreamableHTTP(t *testing.T) {
	const longKey = "0123456789abcdef0123456789abcdef" // 32 chars

	for _, addr := range []string{"127.0.0.1", "::1", "localhost"} {
		t.Run("loopback/"+addr, func(t *testing.T) {
			useTLS, useAuth, err := validateStreamableHTTP(StreamableHTTPConfig{Address: addr})
			require.NoError(t, err)
			assert.False(t, useTLS)
			assert.False(t, useAuth)
		})
	}

	t.Run("loopback with a key still enforces auth", func(t *testing.T) {
		useTLS, useAuth, err := validateStreamableHTTP(StreamableHTTPConfig{
			Address: "127.0.0.1", PreSharedKey: "a-key",
		})
		require.NoError(t, err)
		assert.False(t, useTLS)
		assert.True(t, useAuth)
	})

	for _, addr := range []string{"0.0.0.0", "::", "192.168.1.10", ""} {
		t.Run("needs-tls/"+addr, func(t *testing.T) {
			_, _, err := validateStreamableHTTP(StreamableHTTPConfig{Address: addr})
			require.Error(t, err)
			assert.Contains(t, err.Error(), "requires TLS")
		})
	}

	cert := filepath.Join(t.TempDir(), "cert.pem")
	key := filepath.Join(t.TempDir(), "key.pem")
	require.NoError(t, os.WriteFile(cert, []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(key, []byte("x"), 0o600))

	t.Run("missing cert file is refused", func(t *testing.T) {
		_, _, err := validateStreamableHTTP(StreamableHTTPConfig{
			Address: "0.0.0.0", TLSCertFile: "/no/such/cert", TLSKeyFile: key, PreSharedKey: longKey,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "certificate file not found")
	})

	t.Run("TLS present but no pre-shared key is refused", func(t *testing.T) {
		_, _, err := validateStreamableHTTP(StreamableHTTPConfig{
			Address: "0.0.0.0", TLSCertFile: cert, TLSKeyFile: key, PreSharedKey: "",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "pre-shared key")
	})

	t.Run("short pre-shared key is refused", func(t *testing.T) {
		_, _, err := validateStreamableHTTP(StreamableHTTPConfig{
			Address: "0.0.0.0", TLSCertFile: cert, TLSKeyFile: key, PreSharedKey: "too-short",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "at least")
	})

	t.Run("TLS and a long pre-shared key is allowed", func(t *testing.T) {
		useTLS, useAuth, err := validateStreamableHTTP(StreamableHTTPConfig{
			Address: "0.0.0.0", TLSCertFile: cert, TLSKeyFile: key, PreSharedKey: longKey,
		})
		require.NoError(t, err)
		assert.True(t, useTLS)
		assert.True(t, useAuth)
	})
}

// TestRequirePSK validates the auth middleware: a matching x-fme-key passes, a
// wrong or missing key is rejected with 401.
func TestRequirePSK(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	h := requirePSK(next, "secret")

	t.Run("correct key passes", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("x-fme-key", "secret")
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	for name, key := range map[string]string{"wrong": "nope", "missing": ""} {
		t.Run(name+" key rejected", func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			if key != "" {
				req.Header.Set("x-fme-key", key)
			}
			h.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}

// TestRun_StreamableHTTP_NonLoopbackWithoutTLSRefused validates that Run fails
// closed on a non-loopback bind with no TLS configured rather than exposing the
// tool surface.
func TestRun_StreamableHTTP_NonLoopbackWithoutTLSRefused(t *testing.T) {
	err := Run("streamable-http", StreamableHTTPConfig{Address: "0.0.0.0", Port: 8080})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires TLS")
}
