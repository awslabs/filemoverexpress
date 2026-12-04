package versioncheck

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSemver(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want semver
		ok   bool
	}{
		{"plain", "1.2.0", semver{1, 2, 0, ""}, true},
		{"v prefix", "v1.2.3", semver{1, 2, 3, ""}, true},
		{"prerelease", "1.2.0-rc2", semver{1, 2, 0, "rc2"}, true},
		{"prerelease dotted", "1.2.0-rc.1", semver{1, 2, 0, "rc.1"}, true},
		{"build metadata dropped", "1.2.0+build.5", semver{1, 2, 0, ""}, true},
		{"prerelease and build", "1.2.0-rc.1+build.5", semver{1, 2, 0, "rc.1"}, true},
		{"whitespace", "  1.2.0  ", semver{1, 2, 0, ""}, true},
		{"empty", "", semver{}, false},
		{"only v", "v", semver{}, false},
		{"two fields", "1.2", semver{}, false},
		{"four fields", "1.2.3.4", semver{}, false},
		{"non numeric", "1.x.0", semver{}, false},
		{"negative", "1.-2.0", semver{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseSemver(tt.in)
			assert.Equal(t, tt.ok, ok)
			if tt.ok {
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestSemverCompare(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{"equal", "1.2.0", "1.2.0", 0},
		{"major higher", "2.0.0", "1.9.9", 1},
		{"major lower", "1.0.0", "2.0.0", -1},
		{"minor higher", "1.3.0", "1.2.9", 1},
		{"patch higher", "1.2.1", "1.2.0", 1},
		{"patch lower", "1.2.0", "1.2.1", -1},
		{"release beats prerelease", "1.2.0", "1.2.0-rc2", 1},
		{"prerelease below release", "1.2.0-rc2", "1.2.0", -1},
		{"equal prerelease", "1.2.0-rc1", "1.2.0-rc1", 0},
		{"numeric prerelease order", "1.2.0-rc.1", "1.2.0-rc.2", -1},
		{"numeric below alphanumeric", "1.2.0-1", "1.2.0-alpha", -1},
		{"alphanumeric above numeric", "1.2.0-alpha", "1.2.0-1", 1},
		{"alphanumeric lexical", "1.2.0-alpha", "1.2.0-beta", -1},
		{"longer prerelease is higher", "1.2.0-rc.1.1", "1.2.0-rc.1", 1},
		{"v prefixes", "v1.2.0", "v1.1.0", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, ok := parseSemver(tt.a)
			require.True(t, ok)
			b, ok := parseSemver(tt.b)
			require.True(t, ok)
			assert.Equal(t, tt.want, a.compare(b))
		})
	}
}
