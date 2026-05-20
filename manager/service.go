package manager

import "github.com/jarmocluyse/git-dash/config"

type Service interface {
	Init()
	GetRepos() []Repo
}

type service struct {
	config config.Service
	repos  []Repo
}

func New(config config.Service) Service {
	return &service{
		config,
		[]Repo{},
	}

}

func (s *service) Init() {
	// TODO: this should be done better
	for _, item := range s.config.GetDirs() {
		repo := Repo{
			Path: item,
		}
		s.repos = append(s.repos, repo)

	}
}
