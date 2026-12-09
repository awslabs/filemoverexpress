// Package profilename validates transfer profile names that are used as file names on disk.
package profilename

import (
	"fmt"
	"path/filepath"
	"strings"

	fmeErrors "github.com/awslabs/filemoverexpress/fme-errors"
)

// Validate rejects names that could escape the directory they are stored in (path traversal), since
// the profile name is used directly as a filename. Path separators and the "." and ".." components
// are what enable traversal, so a ".." inside a longer name (for example "v1..v2") is accepted.
func Validate(name string) error {
	if name == "" {
		return fmeErrors.ErrProfileNameRequired
	}
	if name == "." || name == ".." || name != filepath.Base(name) || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%w %q", fmeErrors.ErrInvalidProfileName, name)
	}
	return nil
}
