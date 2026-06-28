package git

type Repo interface {
	CurrentBranch() (string, error)
	HasChanges() (bool, error)
	AheadBehind() (int, int, error)
}

type Backend interface {
	IsRepo(path string) bool
	OpenRepo(path string) (Repo, error)
	Name() string
}

var Default = NewNativeBackend()

func NewNativeBackend() Backend {
	return &nativeBackend{}
}

