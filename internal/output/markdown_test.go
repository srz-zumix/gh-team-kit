package output

import (
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func TestRenderStructuredMarkdown(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
		want  string
	}{
		{"membership", &github.Membership{Role: github.Ptr("member")}, "```json\n{\n  \"role\": \"member\"\n}\n```\n"},
		{"no invitation", (*github.CollaboratorInvitation)(nil), "```json\nnull\n```\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := render.NewStringRenderer(nil)
			out.Renderer.Markdown = true
			if err := RenderStructured(&out.Renderer, tt.value); err != nil {
				t.Fatal(err)
			}
			if got := out.Stdout.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}
