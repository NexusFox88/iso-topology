package style

import "testing"

func TestCardMarkRespectsWordBoundaries(t *testing.T) {
	for label, want := range map[string]string{
		"PostgreSQL": "iso://si/postgresql", "Docker 容器": "iso://si/docker",
		"外部 Stripe": "iso://si/stripe", "External GitLab": "iso://si/gitlab",
		"内部 Docker 容器": "iso://si/docker", "external Docker / Podman": "",
		"Externalized Docker": "", "内部项目 GitLab": "", "外部": "",
		"Repository": "iso://glyph/code", "Developer": "iso://glyph/user",
		"": "", "SomeCustomSoftware": "", "Dockerish": "",
		"Docker / Podman": "", "Example+Example": "", "Docker Hub": "", "Docker:v2": "",
	} {
		if got := cardMark(label); got != want {
			t.Errorf("%q: got %q want %q", label, got, want)
		}
	}
}
