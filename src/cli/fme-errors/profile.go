package fme_errors

import "errors"

var (
	ErrProfileNameRequired = errors.New("profile name is required")
	ErrInvalidProfileName  = errors.New("invalid profile name")
)
