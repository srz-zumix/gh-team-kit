package collaborator

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func TestRenderListMarkdown(t *testing.T) {
	login, url, name := "fixture-user", "https://example.invalid/fixture-user", "Sample | Profile"
	users := []*gh.GitHubUser{{Login: &login, HTMLURL: &url, Name: &name}}
	newRenderer := func(format string) (*render.Renderer, *bytes.Buffer) {
		renderer := render.NewRenderer(render.RendererOptions{Format: format})
		io, _, stdout, _ := iostreams.Test()
		renderer.IO = io
		return renderer, stdout
	}

	t.Run("default columns", func(t *testing.T) {
		renderer, stdout := newRenderer("markdown")
		if err := RenderList(renderer, users, nil, false, false); err != nil {
			t.Fatal(err)
		}
		got := stdout.String()
		if !regexp.MustCompile(`(?m)^\| +USERNAME +\| +URL +\|\n\|:-+\|:-+\|$`).MatchString(got) ||
			!strings.Contains(got, "| fixture-user | "+url+" |") {
			t.Errorf("expected a Markdown table with USERNAME and URL, got %q", got)
		}
	})

	t.Run("selected columns escape Markdown", func(t *testing.T) {
		renderer, stdout := newRenderer("markdown")
		if err := RenderList(renderer, users, []string{"NAME"}, false, true); err != nil {
			t.Fatal(err)
		}
		got := stdout.String()
		if !regexp.MustCompile(`(?m)^\| +NAME +\|$`).MatchString(got) || !strings.Contains(got, `| Sample \| Profile |`) {
			t.Errorf("expected a single escaped NAME column, got %q", got)
		}
	})

	t.Run("names only", func(t *testing.T) {
		for _, tc := range []struct {
			format string
			want   string
		}{
			{"md", "- fixture-user"},
			{"", "fixture-user"},
		} {
			renderer, stdout := newRenderer(tc.format)
			if err := RenderList(renderer, users, nil, true, false); err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(stdout.String()); got != tc.want {
				t.Errorf("format=%q: got %q, want %q", tc.format, got, tc.want)
			}
		}
	})
}
