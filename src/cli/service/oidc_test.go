package service

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/awslabs/filemoverexpress/types/configtypes"
)

func TestMapTransferProfileToOIDCConfig_IncludesRegion(t *testing.T) {
	tp := configtypes.TransferProfile{
		Region: "eu-west-2",
		OIDCConfig: &configtypes.OIDCConfig{
			IssuerURL: "https://issuer.example.com",
			ClientID:  "client-id",
			RoleARN:   "arn:aws:iam::123456789012:role/TestRole",
		},
	}

	cfg := mapTransferProfileToOIDCConfig(tp)

	assert.Equal(t, tp.Region, cfg.Region)
}
