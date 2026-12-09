package profilename

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fmeErrors "github.com/awslabs/filemoverexpress/fme-errors"
)

func TestValidate_AcceptsPlainNames(t *testing.T) {
	for _, name := range []string{"default", "my-profile", "my_profile.v2", "Profile 1", "Show..v2", "a..b"} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, Validate(name))
		})
	}
}

func TestValidate_RejectsEmptyName(t *testing.T) {
	require.ErrorIs(t, Validate(""), fmeErrors.ErrProfileNameRequired)
}

func TestValidate_RejectsTraversalAndSeparators(t *testing.T) {
	for _, name := range []string{".", "..", "../outside", "../../outside", "sub/profile", `sub\profile`, "/abs/path"} {
		t.Run(name, func(t *testing.T) {
			err := Validate(name)
			require.ErrorIs(t, err, fmeErrors.ErrInvalidProfileName)
			assert.Contains(t, err.Error(), "invalid profile name")
		})
	}
}
