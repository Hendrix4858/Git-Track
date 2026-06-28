package git

type Backend interface {
	IsRepo(path string) bool
	CurrentBranch(path string) (string, error)
	HasChanges(path string) (bool, error)
	AheadBehind(path string) (ahead, behind int, err error)
	Name() string
}

var Default = NewNativeBackend()

func NewNativeBackend() Backend {
	return &nativeBackend{}
}

func NewCLIBackend() Backend {
	return &cliBackend{}
}
