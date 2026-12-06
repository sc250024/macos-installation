package filesys

// OS performs filesystem operations against the real filesystem, wrapping each
// os package call so the failing path appears in the error.
//
// Command services declare their own narrow interface over the subset they use and
// take OS as the production implementation, which keeps every service's error text
// consistent without each one repeating these wrappers.
type OS struct{}
