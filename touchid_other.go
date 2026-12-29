//go:build !darwin || !cgo

package main

import "errors"

// touchID always refuses, so merging is impossible without a fingerprint reader.
func touchID(string) error { return errors.New("merging needs Touch ID, which only works on macOS") }
