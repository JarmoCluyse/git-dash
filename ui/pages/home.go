package pages

import (
	"fmt"
	"strings"

	"github.com/jarmocluyse/git-dash/manager"
)

type HomePage struct {
	manager manager.Service
}

func NewHomePage(manager manager.Service) Page {
	return &HomePage{
		manager: manager,
	}
}

func (h *HomePage) String() string {
	var page strings.Builder

	page.WriteString("home \n")
	fmt.Fprintf(&page, "%d repos \n", len(h.manager.GetRepos()))
	for _, repo := range h.manager.GetRepos() {
		page.WriteString(repo.Path + "\n")
	}

	return page.String()
}
