package service

import (
	"errors"
	"reflect"

	"github.com/awslabs/filemoverexpress/core/auth"
	"github.com/awslabs/filemoverexpress/types/configtypes"
)

var (
	// oidcProvider holds the package-level OIDC provider for RPC handlers.
	oidcProvider          *auth.OIDCProvider
	errOIDCNotInitialized = errors.New("OIDC provider not initialized")
	errProfileNotOIDC     = errors.New("transfer profile is not configured for OIDC authentication")
	errMissingOIDCConfig  = errors.New("transfer profile has OIDC auth method but missing oidc_config")
)

// SetOIDCProvider sets the OIDC provider used by the service RPC handlers.
func SetOIDCProvider(provider *auth.OIDCProvider) {
	oidcProvider = provider
}

func invalidateReplacedOIDCProfiles(
	oldProfiles, newProfiles map[string]configtypes.TransferProfile,
) error {
	if oidcProvider == nil {
		return nil
	}
	for name, oldProfile := range oldProfiles {
		newProfile, exists := newProfiles[name]
		if !exists || oldProfile.AuthMethod != configtypes.AuthMethodOIDC {
			continue
		}
		if newProfile.AuthMethod == configtypes.AuthMethodOIDC &&
			reflect.DeepEqual(oldProfile.OIDCConfig, newProfile.OIDCConfig) {
			continue
		}
		if err := oidcProvider.Logout(name); err != nil {
			return err
		}
	}
	return nil
}
