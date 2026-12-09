package versioncheck

import (
	"strconv"
	"strings"
)

// semver is a parsed MAJOR.MINOR.PATCH version with an optional pre-release.
// Build metadata (everything after a "+") is parsed and ignored, per SemVer.
type semver struct {
	major      int
	minor      int
	patch      int
	prerelease string
}

// parseSemver parses a version string such as "1.2.0", "v1.2.0",
// "1.2.0-rc2" or "1.2.0-rc.1+build.5". A leading "v" is accepted and
// stripped. ok is false when the core MAJOR.MINOR.PATCH is not three
// numeric fields.
func parseSemver(raw string) (semver, bool) {
	v := strings.TrimSpace(raw)
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return semver{}, false
	}

	// Drop build metadata (SemVer: ignored for precedence).
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}

	core := v
	var pre string
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		core = v[:idx]
		pre = v[idx+1:]
	}

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return semver{}, false
	}

	nums := [3]int{}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return semver{}, false
		}
		nums[i] = n
	}

	return semver{major: nums[0], minor: nums[1], patch: nums[2], prerelease: pre}, true
}

// compare returns -1 if a < b, 0 if a == b, 1 if a > b, following SemVer
// precedence: core fields first, then pre-release (a version with a
// pre-release ranks lower than the same version without one).
func (a semver) compare(b semver) int {
	if c := compareInts(a.major, b.major); c != 0 {
		return c
	}
	if c := compareInts(a.minor, b.minor); c != 0 {
		return c
	}
	if c := compareInts(a.patch, b.patch); c != 0 {
		return c
	}
	return comparePrerelease(a.prerelease, b.prerelease)
}

func compareInts(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// comparePrerelease implements SemVer pre-release precedence. An empty
// pre-release (a normal release) always outranks a non-empty one.
func comparePrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}

	aIDs := strings.Split(a, ".")
	bIDs := strings.Split(b, ".")
	for i := 0; i < len(aIDs) && i < len(bIDs); i++ {
		if c := comparePrereleaseID(aIDs[i], bIDs[i]); c != 0 {
			return c
		}
	}
	return compareInts(len(aIDs), len(bIDs))
}

// comparePrereleaseID compares a single dot-separated pre-release identifier.
// Numeric identifiers rank lower than alphanumeric ones; numeric compare
// numerically, alphanumeric compare lexically (ASCII).
func comparePrereleaseID(a, b string) int {
	aNum, aErr := strconv.Atoi(a)
	bNum, bErr := strconv.Atoi(b)
	aIsNumeric := aErr == nil
	bIsNumeric := bErr == nil
	switch {
	case aIsNumeric && bIsNumeric:
		return compareInts(aNum, bNum)
	case aIsNumeric:
		return -1
	case bIsNumeric:
		return 1
	default:
		return strings.Compare(a, b)
	}
}
