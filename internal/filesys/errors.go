package filesys

import "errors"

// ErrNotFileOrDir indicates a path that is neither a regular file nor a directory.
var ErrNotFileOrDir = errors.New("path is neither a file nor a directory")
