//go:build !windows

package door

// mineListens: Job Hunt runs on Windows; elsewhere it is only built and tested.
func mineListens(int) bool { return true }
