package ui

import (
	"github.com/jarmocluyse/git-dash/manager"
	"github.com/jarmocluyse/git-dash/ui/pages"
)

// houses the modal state
type Model struct {
	manager manager.Service
	pages   map[string]pages.Page
}

func NewModel(manager manager.Service) Model {
	m := Model{
		pages: map[string]pages.Page{},
	}
	m.pages["home"] = pages.NewHomePage(manager)

	return m
}
