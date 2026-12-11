//go:build windows

package storage

import (
	"errors"
	"syscall"
)

// Windows error codes that a rename may return while another process briefly
// holds the source or target open.
const (
	errorAccessDenied     syscall.Errno = 5  // ERROR_ACCESS_DENIED: target open without FILE_SHARE_DELETE
	errorSharingViolation syscall.Errno = 32 // ERROR_SHARING_VIOLATION
	errorLockViolation    syscall.Errno = 33 // ERROR_LOCK_VIOLATION
)

// isTransientRenameErr reports whether a failed rename is worth retrying:
// sharing, lock, or access-denied errors caused by another process holding
// the file open.
func isTransientRenameErr(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	switch errno {
	case errorAccessDenied, errorSharingViolation, errorLockViolation:
		return true
	}
	return false
}
