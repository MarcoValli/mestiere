package cli

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/polarity-dev/mestiere/internal/testutil"
)

func TestPeek(t *testing.T) {
	testutil.Isolate(t)
	reg := testutil.NewRegistry(t)
	reg.Skill("frontend", "forms", "Use labels.")
	reg.Write("skills/frontend/frontend-forms/references/aria.md", "aria notes")
	reg.Commit("forms")

	projectDir := filepath.Join(t.TempDir(), "app")
	testutil.InitRepo(t, projectDir)
	app := run{t: t, dir: projectDir}
	app.ok("init", "--agents", "claude")
	app.ok("registry", "add", "polarity", reg.Dir)
	manifestBefore, _ := os.ReadFile(filepath.Join(projectDir, "skills.yaml"))

	for _, target := range []string{"polarity", reg.Dir + ".git/"} {
		out := app.ok("peek", target, "frontend-forms")
		if !strings.Contains(out, "skill: frontend/forms from") || !strings.Contains(out, "references/aria.md") || !strings.Contains(out, "Use labels.") {
			t.Fatalf("peek %s output:\n%s", target, out)
		}
		dir := regexp.MustCompile(`folder: (.+)`).FindStringSubmatch(out)[1]
		if data, err := os.ReadFile(filepath.Join(dir, "references/aria.md")); err != nil || string(data) != "aria notes" {
			t.Fatalf("peeked reference = %q, %v", data, err)
		}
	}
	if after, _ := os.ReadFile(filepath.Join(projectDir, "skills.yaml")); string(after) != string(manifestBefore) {
		t.Fatalf("skills.yaml changed:\n%s", after)
	}
	if _, err := os.Stat(filepath.Join(projectDir, ".agents/skills/frontend-forms")); !os.IsNotExist(err) {
		t.Fatalf("peek installed the skill: %v", err)
	}

	other := testutil.NewRegistry(t)
	other.Skill("ops", "deploy", "Ship it.")
	other.Commit("deploy")
	_, errOut, err := app.exec("peek", other.Dir, "ops/deploy")
	if !errors.Is(err, errPeekUnconfirmed) || !strings.Contains(errOut, "warning: "+other.Dir+" isn't a registry configured") {
		t.Fatalf("unconfigured peek: err = %v, stderr = %s", err, errOut)
	}
	if out := app.ok("peek", "--yes", other.Dir, "ops/deploy"); !strings.Contains(out, "Ship it.") {
		t.Fatalf("peek --yes output:\n%s", out)
	}

	plain := testutil.NewRegistry(t)
	plain.Remove("registry.yaml")
	plain.Write("skills/review/SKILL.md", "---\nname: review\ndescription: Review code.\n---\n\nRead the diff.\n")
	plain.Commit("review")
	if out := app.ok("peek", "-y", plain.Dir, "review"); !strings.Contains(out, "Read the diff.") {
		t.Fatalf("plain peek output:\n%s", out)
	}

	if _, _, err := app.exec("peek", "polarity", "frontend"); err == nil || !strings.Contains(err.Error(), "is a namespace") {
		t.Fatalf("namespace peek err = %v", err)
	}
	if _, _, err := app.exec("peek", "nope", "frontend/forms"); err == nil || !strings.Contains(err.Error(), `unknown registry "nope"`) {
		t.Fatalf("unknown registry err = %v", err)
	}
}
