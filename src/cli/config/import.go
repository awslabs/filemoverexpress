package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	yamlv3 "gopkg.in/yaml.v3"

	"github.com/awslabs/filemoverexpress/constants"
	"github.com/awslabs/filemoverexpress/core/auth/profilename"
	"github.com/awslabs/filemoverexpress/types/configtypes"
)

const (
	transferProfileImportVersion = 1
)

var (
	errTransferProfileImportVersion = errors.New("unsupported transfer profile import version")
	bucketNamePattern               = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)
)

type (
	transferProfileImport struct {
		Version   int                      `yaml:"version"`
		Protocols transferProfileProtocols `yaml:"protocols"`
	}
	transferProfileProtocols struct {
		S3 transferProfileS3 `yaml:"s3"`
	}
	transferProfileS3 struct {
		TransferProfiles map[string]configtypes.TransferProfile `yaml:"transferProfiles"`
	}
)

// ParseTransferProfileImport validates a narrow profile document before it is
// allowed to touch the active configuration. Unknown fields are rejected so a
// profile cannot smuggle daemon, credential, notification, or hot-folder settings.
func ParseTransferProfileImport(contents []byte) (map[string]configtypes.TransferProfile, error) {
	decoder := yamlv3.NewDecoder(bytes.NewReader(contents))
	decoder.KnownFields(true)

	var imported transferProfileImport
	if err := decoder.Decode(&imported); err != nil {
		return nil, fmt.Errorf("invalid transfer profile document: %w", err)
	}
	if err := rejectAdditionalYAMLDocument(decoder); err != nil {
		return nil, err
	}
	if imported.Version != transferProfileImportVersion {
		return nil, fmt.Errorf("%w: %d", errTransferProfileImportVersion, imported.Version)
	}

	profiles := imported.Protocols.S3.TransferProfiles
	if len(profiles) == 0 {
		return nil, errors.New("transfer profile document contains no profiles")
	}

	parsed := make(map[string]configtypes.TransferProfile, len(profiles))
	for name, profile := range profiles {
		normalized, err := normalizeImportedProfile(name, profile)
		if err != nil {
			return nil, err
		}
		parsed[name] = normalized
	}
	return parsed, nil
}

func rejectAdditionalYAMLDocument(decoder *yamlv3.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	switch {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return fmt.Errorf("invalid transfer profile document: %w", err)
	default:
		return errors.New("transfer profile document must contain exactly one YAML document")
	}
}

func normalizeImportedProfile(name string, profile configtypes.TransferProfile) (configtypes.TransferProfile, error) {
	if err := profilename.Validate(name); err != nil {
		return configtypes.TransferProfile{}, fmt.Errorf("invalid transfer profile name: %w", err)
	}
	if profile.Name != "" && profile.Name != name {
		return configtypes.TransferProfile{}, fmt.Errorf("transfer profile %q has conflicting name %q", name, profile.Name)
	}
	if !bucketNamePattern.MatchString(profile.Bucket) {
		return configtypes.TransferProfile{}, fmt.Errorf("transfer profile %q has invalid bucket name", name)
	}
	if strings.TrimSpace(profile.Region) == "" {
		return configtypes.TransferProfile{}, fmt.Errorf("transfer profile %q requires a region", name)
	}
	if strings.TrimSpace(profile.Paths.Local) != "" {
		return configtypes.TransferProfile{}, fmt.Errorf("transfer profile %q cannot import a local path", name)
	}

	switch profile.AuthMethod {
	case configtypes.AuthMethodUnspecified, configtypes.AuthMethodAWSProfile:
		profile.AuthMethod = configtypes.AuthMethodAWSProfile
		profile.OIDCConfig = nil
	case configtypes.AuthMethodOIDC:
		if err := validateImportedOIDCConfig(name, profile.OIDCConfig); err != nil {
			return configtypes.TransferProfile{}, err
		}
		if len(profile.OIDCConfig.Scopes) == 0 {
			profile.OIDCConfig.Scopes = []string{"openid", "email", "profile", "offline_access"}
		}
	case configtypes.AuthMethodAccessKey:
		return configtypes.TransferProfile{}, fmt.Errorf(
			"transfer profile %q cannot import access-key authentication; configure credentials in File Mover",
			name,
		)
	default:
		return configtypes.TransferProfile{}, fmt.Errorf("transfer profile %q has unknown auth method", name)
	}

	profile.Name = name
	profile.AccessKeyID = ""
	if profile.Checksums.Algorithm == "" {
		profile.Checksums.Algorithm = constants.DefaultChecksumAlgorithm
	}
	if profile.StorageClass == "" {
		profile.StorageClass = "standard"
	}
	if profile.ChunkSize < constants.MinChunkSize {
		profile.ChunkSize = constants.DefaultChunkSize
	}
	if profile.Threads < 1 {
		profile.Threads = constants.DefaultThreads
	}
	return profile, nil
}

func validateImportedOIDCConfig(name string, cfg *configtypes.OIDCConfig) error {
	if cfg == nil {
		return fmt.Errorf("transfer profile %q requires oidcConfig for OIDC authentication", name)
	}
	if strings.TrimSpace(cfg.CustomCABundle) != "" {
		return fmt.Errorf("transfer profile %q cannot import a custom CA bundle path", name)
	}
	for field, value := range map[string]string{
		"issuerUrl": cfg.IssuerURL,
		"clientId":  cfg.ClientID,
		"roleArn":   cfg.RoleARN,
	} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("transfer profile %q requires oidcConfig.%s", name, field)
		}
	}
	return nil
}

// ImportTransferProfiles serializes a profile merge against the latest
// configuration and returns conflicts without mutating configuration.
func ImportTransferProfiles(
	imported map[string]configtypes.TransferProfile,
	approvedOverwrites []string,
	afterCommit func(map[string]configtypes.TransferProfile),
) ([]string, []string, error) {
	configLock.Lock()
	defer configLock.Unlock()

	if !initialized {
		return nil, nil, errors.New("configuration has not been initialized")
	}
	cfg := cachedCfg.Load().(configtypes.FmeConfig)
	existing := maps.Clone(cfg.Protocols.S3.TransferProfiles)
	if existing == nil {
		existing = make(map[string]configtypes.TransferProfile)
	}

	names := make([]string, 0, len(imported))
	conflicts := make([]string, 0)
	replaced := make(map[string]configtypes.TransferProfile)
	approved := make(map[string]struct{}, len(approvedOverwrites))
	for _, name := range approvedOverwrites {
		approved[name] = struct{}{}
	}
	for name, profile := range imported {
		if previous, found := existing[name]; found {
			if _, overwriteApproved := approved[name]; !overwriteApproved {
				conflicts = append(conflicts, name)
				continue
			}
			replaced[name] = previous
		}
		existing[name] = profile
		names = append(names, name)
	}
	sort.Strings(names)
	sort.Strings(conflicts)
	if len(conflicts) > 0 {
		return names, conflicts, nil
	}
	cfg.Protocols.S3.TransferProfiles = existing
	if err := saveImportedTransferProfiles(&cfg); err != nil {
		return nil, nil, err
	}
	if afterCommit != nil {
		afterCommit(replaced)
	}
	return names, nil, nil
}

// saveImportedTransferProfiles creates a one-file rollback copy before atomically
// replacing the active configuration. The caller holds configLock.
func saveImportedTransferProfiles(cfg *configtypes.FmeConfig) error {
	if cfg == nil {
		return errors.New("imported configuration is nil")
	}

	existing, err := os.ReadFile(configFile)
	switch {
	case err == nil:
		if err := os.WriteFile(configFile+".bak", existing, 0600); err != nil {
			return fmt.Errorf("failed to back up configuration: %w", err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("failed to read existing configuration: %w", err)
	}

	data, err := yamlv3.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal imported configuration: %w", err)
	}

	temp, err := os.CreateTemp(filepath.Dir(configFile), ".configuration-import-*.yaml")
	if err != nil {
		return fmt.Errorf("failed to create imported configuration: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)

	if err := temp.Chmod(0600); err != nil {
		_ = temp.Close()
		return fmt.Errorf("failed to secure imported configuration: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return fmt.Errorf("failed to write imported configuration: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("failed to close imported configuration: %w", err)
	}
	if err := os.Rename(tempName, configFile); err != nil {
		return fmt.Errorf("failed to replace imported configuration: %w", err)
	}

	cachedCfg.Store(*cfg)
	initialized = true
	return nil
}
