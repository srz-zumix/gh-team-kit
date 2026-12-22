package output

import (
	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func RenderTeam(renderer *render.Renderer, team *github.Team) error {
	if renderer.Markdown {
		return renderer.RenderTeams([]*github.Team{team}, nil)
	}
	return renderer.RenderExportedData(team)
}

func RenderUser(renderer *render.Renderer, user *github.User) error {
	if renderer.Markdown {
		return renderer.RenderUserWithRole([]*github.User{user})
	}
	return renderer.RenderExportedData(user)
}

func RenderStructured(renderer *render.Renderer, value any) error {
	if !renderer.Markdown {
		return renderer.RenderExportedData(value)
	}
	return renderer.RenderJSONCodeBlock(value)
}
