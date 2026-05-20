package manager

type Repo struct {
	Path       string
	Branch     string
	IsBare     bool // is it a bare repo
	SubModules []Repo
	Worktrees  []Repo
	Status     Status
}

type Status struct {
	// TODO: what is a status?

}
