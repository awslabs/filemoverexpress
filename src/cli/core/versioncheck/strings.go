package versioncheck

//revive:disable:line-length-limit
const (
	strUpdateCheckDisabled          = "Update check disabled via %s"
	strUpdateCheckDevBuild          = "Update check skipped for development build %q"
	strUpdateCheckFailed            = "Update check failed: %s"
	strUpdateCheckUnparseableLatest = "Update check: unparseable latest tag %q"
	strUpdateCheckUnparseableNow    = "Update check: unparseable current version %q"
	strUpdateCheckCurrent           = "Update check: running %q is current (latest %q)"
	strNewVersionAvailable          = "A newer version is available: %s (running %s)"
	strGitHubStatusError            = "github releases API returned status %d"
	strGitHubEmptyTag               = "github releases API returned an empty tag"
)
