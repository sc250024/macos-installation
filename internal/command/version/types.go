package version

// BuildInfo holds version and build metadata, typically injected via ldflags.
type BuildInfo struct {
	Version      string
	GitCommit    string
	BuildDate    string
	GitTreeState string
	BuiltBy      string
}
