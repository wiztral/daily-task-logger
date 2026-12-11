//go:build !windows

package storage

// isTransientRenameErr reports whether a failed rename is worth retrying.
// POSIX renames do not fail because another process has the file open, so
// no error is treated as transient.
func isTransientRenameErr(error) bool { return false }
