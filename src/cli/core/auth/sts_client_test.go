package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRealSTSClient_AssumeRoleWithWebIdentity_RequiresRegion(t *testing.T) {
	_, err := NewRealSTSClient().AssumeRoleWithWebIdentity(
		context.Background(),
		"",
		"arn:aws:iam::123456789012:role/TestRole",
		"test-session",
		"token",
		0,
	)

	require.EqualError(t, err, "region is required for STS AssumeRoleWithWebIdentity")
}
