//go:build !windows

package store

// Job Hunt is for Windows. A copy built elsewhere, to work on it, keeps keys
// as they are, in a file only its owner can read.
func systemLocker() *Locker { return nil }
