//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package main

// Axolotl v0.1.0 needs POSIX file locking. Keep the native CLI status path
// for platforms the dependency cannot build.
func runInvocation(run func() int) int {
	return run()
}
