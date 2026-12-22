package collaborator

import (
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func RenderList(renderer *render.Renderer, users []*gh.GitHubUser, fields []string, nameOnly, details bool) error {
	if nameOnly {
		return renderer.RenderNames(users)
	}
	if len(fields) == 0 {
		if details {
			fields = []string{"LOGIN", "NAME", "EMAIL", "SUSPENDED"}
		} else {
			fields = []string{"USERNAME", "URL"}
		}
	}
	return renderer.RenderUsers(users, fields)
}
