//go:build !windows

package main

import "context"

// The legacy SCM service exists only on Windows.
type absentLegacySCM struct{}

func newSystemLegacySCM() legacySCM { return absentLegacySCM{} }

func (absentLegacySCM) Present() (bool, error)       { return false, nil }
func (absentLegacySCM) Elevated() bool               { return false }
func (absentLegacySCM) Remove(context.Context) error { return nil }
