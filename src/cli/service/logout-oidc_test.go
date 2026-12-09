package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/awslabs/filemoverexpress/core/auth"
	fmev1 "github.com/awslabs/filemoverexpress/types/pbtypes/fme/v1"
)

func TestLogoutOIDC_ErrorsWhenProviderNotInitialized(t *testing.T) {
	previous := oidcProvider
	oidcProvider = nil
	t.Cleanup(func() { oidcProvider = previous })

	_, err := (&FileMoverServer{}).LogoutOIDC(
		context.Background(),
		connect.NewRequest(&fmev1.OIDCLogoutRequest{TransferProfile: "any"}),
	)

	require.Error(t, err)
	assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
}

func TestLogoutOIDC_RejectsUnknownAndTraversalProfileNames(t *testing.T) {
	root := t.TempDir()
	cacheDir := filepath.Join(root, "oidc-tokens")
	require.NoError(t, os.MkdirAll(cacheDir, 0o700))

	victim := filepath.Join(root, "victim.enc")
	require.NoError(t, os.WriteFile(victim, []byte("keep me"), 0o600))

	previous := oidcProvider
	oidcProvider = auth.NewOIDCProvider(cacheDir, nil)
	t.Cleanup(func() { oidcProvider = previous })

	for _, name := range []string{"", "../victim", "nonexistent-profile-for-test"} {
		t.Run(name, func(t *testing.T) {
			_, err := (&FileMoverServer{}).LogoutOIDC(
				context.Background(),
				connect.NewRequest(&fmev1.OIDCLogoutRequest{TransferProfile: name}),
			)

			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))

			_, statErr := os.Stat(victim)
			require.NoError(t, statErr, "file outside the token directory must survive")
		})
	}
}
