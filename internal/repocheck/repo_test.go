// Package repocheck holds tests of what builds, releases and installs
// HassFleet: files of the repository that no Go package reads.
package repocheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// A tag or branch of an action can be moved to other code; a commit cannot.
func TestActionsArePinned(t *testing.T) {
	names, err := filepath.Glob("../../.github/workflows/*.yml")
	if err != nil || len(names) == 0 {
		t.Fatal(names, err)
	}
	pinned := regexp.MustCompile(`^[\w./-]+@[0-9a-f]{40} # v\d+\.\d+\.\d+$`)
	for _, name := range names {
		src := read(t, ".github/workflows/"+filepath.Base(name))
		for _, m := range regexp.MustCompile(`(?m)^\s*(?:- )?uses:\s*(.+)$`).FindAllStringSubmatch(src, -1) {
			if !strings.HasPrefix(m[1], "./") && !pinned.MatchString(m[1]) {
				t.Errorf("%s: %q is not pinned to a commit with its version", name, m[1])
			}
		}
		// The token of the job must not stay in the checkout.
		if n, m := strings.Count(src, "actions/checkout@"), strings.Count(src, "persist-credentials: false"); n != m {
			t.Errorf("%s: %d checkouts, %d with persist-credentials: false", name, n, m)
		}
	}
}

func TestReleaseIsGated(t *testing.T) {
	src := read(t, ".github/workflows/release.yml")
	for _, want := range []string{
		"uses: ./.github/workflows/ci.yml", "needs: test", "fetch-depth: 0",
		"git merge-base --is-ancestor HEAD origin/main",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("release.yml lacks %q", want)
		}
	}
	// Before anything can be pushed.
	if a, b := strings.Index(src, "merge-base"), strings.Index(src, "docker/login-action"); a < 0 || a > b {
		t.Error("release.yml signs in to the registry before it checks the tag")
	}
	if !strings.Contains(read(t, ".github/workflows/ci.yml"), "workflow_call:") {
		t.Error("ci.yml cannot be called by the release")
	}
	// The two images that run privileged while the release is built.
	digest := `@sha256:[0-9a-f]{64}`
	for _, want := range []string{`image: \S*tonistiigi/binfmt:\S+` + digest, `driver-opts: image=moby/buildkit:\S+` + digest} {
		if !regexp.MustCompile(want).MatchString(src) {
			t.Errorf("release.yml does not pin %s", want)
		}
	}
	bot := read(t, ".github/dependabot.yml")
	for _, want := range []string{"package-ecosystem: github-actions", "package-ecosystem: docker"} {
		if !strings.Contains(bot, want) {
			t.Errorf("dependabot.yml lacks %q", want)
		}
	}
}

func TestDockerfile(t *testing.T) {
	src := read(t, "Dockerfile")
	stages := map[string]bool{}
	pinned := regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)
	for _, m := range regexp.MustCompile(`(?m)^FROM (?:--platform=\S+ )?(\S+)(?: AS (\S+))?$`).FindAllStringSubmatch(src, -1) {
		image := m[1]
		if !stages[image] && !strings.HasPrefix(image, "connector-$") && !pinned.MatchString(image) {
			t.Errorf("FROM %s is not pinned by digest", image)
		}
		stages[m[2]] = true
	}
	// "apk add" alone keeps the packages of the base image, fixed or not.
	if !strings.Contains(src, "apk upgrade --no-cache && apk add --no-cache ") {
		t.Error("the image does not upgrade its packages")
	}
}

// Every Compose example that runs HassFleet or its connector limits what the
// container can do.
func TestComposeExamplesAreHardened(t *testing.T) {
	for name, n := range map[string]int{"README.md": 1, "addons/README.md": 1, "docs/connect-your-home.md": 1, "internal/manager/web/app.js": 1} {
		src := read(t, name)
		for _, line := range []string{"restart: unless-stopped", "cap_drop: [ALL]", `security_opt: ["no-new-privileges:true"]`, "read_only: true", "mem_limit: ", "pids_limit: "} {
			if got := strings.Count(src, line); got != n {
				t.Errorf("%s: %q %d times, want %d", name, line, got, n)
			}
		}
	}
}

// The connector app asks for the "homeassistant" role for one call. When this
// fails, look at hassio_role again and at what DOCS.md says about it.
func TestSupervisorRole(t *testing.T) {
	names, err := filepath.Glob("../ha/*.go")
	if err != nil || len(names) == 0 {
		t.Fatal(names, err)
	}
	var calls, needRole []string
	for _, name := range names {
		for _, m := range regexp.MustCompile(`SupervisorURL\s*\+\s*"([^"]*)"`).FindAllStringSubmatch(read(t, "internal/ha/"+filepath.Base(name)), -1) {
			calls = append(calls, m[1])
			// Every app may read /info and /<part>/info.
			if m[1] != "/info" && !strings.HasSuffix(m[1], "/info") {
				needRole = append(needRole, m[1])
			}
		}
	}
	if len(calls) == 0 || !slices.Equal(needRole, []string{"/core/stats"}) {
		t.Errorf("calls that need a role: %v (of %v)", needRole, calls)
	}
	if !strings.Contains(read(t, "hassfleet-connector/config.yaml"), "hassio_role: homeassistant\n") {
		t.Error("the connector app's role changed")
	}
	if !strings.Contains(read(t, "hassfleet-connector/DOCS.md"), "`homeassistant` role") {
		t.Error("DOCS.md does not say why the app asks for its role")
	}
}

// Every library in a program is named in the notices, with its version.
func TestThirdPartyNotices(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	notices := read(t, "THIRD_PARTY_NOTICES.md")
	for _, program := range []string{"./cmd/manager", "./cmd/connector"} {
		for _, arch := range []string{"amd64", "arm64"} {
			cmd := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", program)
			cmd.Dir = filepath.Join("..", "..")
			cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch, "CGO_ENABLED=0")
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			for _, mod := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				if mod != "" && !seen[mod] && !strings.Contains(notices, "\n## "+mod+"\n") {
					t.Errorf("THIRD_PARTY_NOTICES.md lacks %q, in %s", mod, program)
				}
				seen[mod] = true
			}
		}
	}
}
