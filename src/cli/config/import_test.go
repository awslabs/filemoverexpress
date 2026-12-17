package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/awslabs/filemoverexpress/types/configtypes"
)

const validProfileImport = `version: 1
protocols:
  s3:
    transferProfiles:
      studio:
        bucket: studio-ingress
        region: eu-west-2
        authMethod: 2
        oidcConfig:
          issuerUrl: https://login.example.com/tenant/v2.0
          clientId: public-client
          roleArn: arn:aws:iam::EXAMPLE:role/studio
          scopes: [openid, email, profile, offline_access]
        paths:
          remote: _Studio/
`

func TestParseTransferProfileImport(t *testing.T) {
	profiles, err := ParseTransferProfileImport([]byte(validProfileImport))

	require.NoError(t, err)
	require.Contains(t, profiles, "studio")
	assert.Equal(t, "studio", profiles["studio"].Name)
	assert.Equal(t, configtypes.AuthMethodOIDC, profiles["studio"].AuthMethod)
	assert.Equal(t, "_Studio/", profiles["studio"].Paths.Remote)
	assert.Positive(t, profiles["studio"].ChunkSize)
	assert.Positive(t, profiles["studio"].Threads)
}

func TestParseTransferProfileImportRejectsUnsafeDocuments(t *testing.T) {
	tests := map[string]string{
		"missing version": `protocols:
  s3:
    transferProfiles: {}
`,
		"unknown root field": `version: 1
hotFolders: []
protocols:
  s3:
    transferProfiles: {}
`,
		"credential field": `version: 1
protocols:
  s3:
    transferProfiles:
      studio:
        bucket: studio-ingress
        region: eu-west-2
        secretAccessKey: secret
`,
		"access key auth": `version: 1
protocols:
  s3:
    transferProfiles:
      studio:
        bucket: studio-ingress
        region: eu-west-2
        authMethod: 3
`,
		"local path": `version: 1
protocols:
  s3:
    transferProfiles:
      studio:
        bucket: studio-ingress
        region: eu-west-2
        paths:
          local: /private/studio
`,
		"custom CA path": `version: 1
protocols:
  s3:
    transferProfiles:
      studio:
        bucket: studio-ingress
        region: eu-west-2
        authMethod: 2
        oidcConfig:
          issuerUrl: https://login.example.com/tenant/v2.0
          clientId: public-client
          roleArn: arn:aws:iam::EXAMPLE:role/studio
          customCaBundle: /private/ca.pem
`,
		"multiple documents": validProfileImport + "---\nversion: 1\n",
	}

	for name, contents := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := ParseTransferProfileImport([]byte(contents))
			require.Error(t, err)
		})
	}
}

func TestImportTransferProfilesBacksUpAndPersists(t *testing.T) {
	originalConfigFile := configFile
	originalCached := LoadConfiguration()
	t.Cleanup(func() {
		configFile = originalConfigFile
		cachedCfg.Store(originalCached)
	})

	dir := t.TempDir()
	configFile = filepath.Join(dir, "configuration.yaml")
	require.NoError(t, os.WriteFile(configFile, []byte("existing: true\n"), 0600))

	cfg := buildDefaultConfig()
	cachedCfg.Store(cfg)
	initialized = true

	names, conflicts, err := ImportTransferProfiles(
		map[string]configtypes.TransferProfile{
			"studio": {Name: "studio", Bucket: "studio-ingress", Region: "eu-west-2"},
		},
		nil,
		nil,
	)
	require.NoError(t, err)
	assert.Equal(t, []string{"studio"}, names)
	assert.Empty(t, conflicts)

	backup, err := os.ReadFile(configFile + ".bak")
	require.NoError(t, err)
	assert.Equal(t, "existing: true\n", string(backup))
	assert.FileExists(t, configFile)
	assert.Contains(t, LoadConfiguration().Protocols.S3.TransferProfiles, "studio")
}

func TestImportTransferProfilesPreservesConflicts(t *testing.T) {
	originalConfigFile := configFile
	originalCached := LoadConfiguration()
	t.Cleanup(func() {
		configFile = originalConfigFile
		cachedCfg.Store(originalCached)
	})

	configFile = filepath.Join(t.TempDir(), "configuration.yaml")
	cfg := buildDefaultConfig()
	cfg.Protocols.S3.TransferProfiles = map[string]configtypes.TransferProfile{
		"studio": {Name: "studio", Bucket: "original"},
	}
	cachedCfg.Store(cfg)
	initialized = true

	_, conflicts, err := ImportTransferProfiles(
		map[string]configtypes.TransferProfile{
			"studio": {Name: "studio", Bucket: "replacement"},
		},
		nil,
		nil,
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"studio"}, conflicts)
	assert.Equal(t, "original", LoadConfiguration().Protocols.S3.TransferProfiles["studio"].Bucket)
	assert.NoFileExists(t, configFile)
}

func TestImportTransferProfilesRequiresExactOverwriteApproval(t *testing.T) {
	originalConfigFile := configFile
	originalCached := LoadConfiguration()
	t.Cleanup(func() {
		configFile = originalConfigFile
		cachedCfg.Store(originalCached)
	})

	configFile = filepath.Join(t.TempDir(), "configuration.yaml")
	cfg := buildDefaultConfig()
	cfg.Protocols.S3.TransferProfiles = map[string]configtypes.TransferProfile{
		"one": {Name: "one", Bucket: "old-one"},
		"two": {Name: "two", Bucket: "old-two"},
	}
	cachedCfg.Store(cfg)
	initialized = true

	_, conflicts, err := ImportTransferProfiles(
		map[string]configtypes.TransferProfile{
			"one": {Name: "one", Bucket: "new-one"},
			"two": {Name: "two", Bucket: "new-two"},
		},
		[]string{"one"},
		nil,
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"two"}, conflicts)
	assert.Equal(t, "old-one", LoadConfiguration().Protocols.S3.TransferProfiles["one"].Bucket)
	assert.Equal(t, "old-two", LoadConfiguration().Protocols.S3.TransferProfiles["two"].Bucket)
}
