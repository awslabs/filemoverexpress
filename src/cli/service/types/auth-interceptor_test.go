package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const testRemoteAddr = "203.0.113.7:4321"

// TestIsAllowed_LocalModeSkipsKeyCheck verifies that when the daemon is not in
// remote mode, the pre-shared key is not consulted and any request is allowed.
func TestIsAllowed_LocalModeSkipsKeyCheck(t *testing.T) {
	i := NewAuthInterceptor(ServiceConfig{Remote: false, PreSharedKey: "the-secret"})

	require.NoError(t, i.isAllowed("", "/fme.Service/Method", testRemoteAddr))
}

// TestIsAllowed_RemoteModeKeyMatch verifies that a correct pre-shared key is
// accepted in remote mode.
func TestIsAllowed_RemoteModeKeyMatch(t *testing.T) {
	i := NewAuthInterceptor(ServiceConfig{Remote: true, PreSharedKey: "the-secret"})

	require.NoError(t, i.isAllowed("the-secret", "/fme.Service/Method", testRemoteAddr))
}

// TestIsAllowed_RemoteModeKeyMismatch verifies that a wrong or empty pre-shared
// key is rejected in remote mode (the constant-time comparison path).
func TestIsAllowed_RemoteModeKeyMismatch(t *testing.T) {
	cases := map[string]string{
		"wrong key":        "not-the-secret",
		"empty key":        "",
		"prefix of secret": "the-secr",
		"longer than key":  "the-secret-extra",
	}

	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			i := NewAuthInterceptor(ServiceConfig{Remote: true, PreSharedKey: "the-secret"})

			require.Error(t, i.isAllowed(header, "/fme.Service/Method", testRemoteAddr))
		})
	}
}
