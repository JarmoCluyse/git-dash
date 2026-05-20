package config

type Service interface {
	GetDirs() []string          // return configured repos
	AddDir(dir string) error    // add dir to config file
	RemoveDir(dir string) error // remove dir from config file

	// TODO: get dir?
	// TODO add a dir
	// TODO remove a dir
}

type service struct {
	dirs []string // configured directories
}

func New() Service {
	return &service{
		dirs: []string{
			// FIXME: this is a hardcoded array for now
			"/home/jarmo/personal/git-dash/current",
		},
	}

}
