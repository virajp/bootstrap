package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

const (
	claudeValues    = "environments = [ \"dev\" ]\n[tools.claude]"
	effectSkill     = ".claude/skills/effect"
	flutterSkill    = ".claude/skills/flutter"
	cloudflareSkill = ".claude/skills/cloudflare"
)

// toolsText changes <from> to <to> in tools.toml of the case, and fails the
// case when the file does not have <from>.
func toolsText(c *rc.Case, from, to string) {
	c.T.Helper()
	text := harness.ReadFile(c.ToolsValues)
	if !strings.Contains(text, from) {
		c.T.Fatalf("tools.toml lacks %q:\n%s", from, text)
	}
	harness.WriteFile(c.T, c.ToolsValues, strings.Replace(text, from, to, 1))
}

// checkSkill: the skill in <dir> has its header, the conventions and local.md.
func checkSkill(c *rc.Case, name, dir string) {
	c.T.Helper()
	c.CheckThat(name+": the skill has the frontmatter and the header", skillHeader(c, dir+"/SKILL.md"))
	c.CheckThat(name+": the references", notEmpty(c.Path(dir+"/references/conventions.md")) &&
		notEmpty(c.Path(dir+"/references/local.md")))
}

// checkSkillGone: a sync with the changed values exits 0 and removes the
// synced files of the skill in <dir>.
func checkSkillGone(c *rc.Case, name, dir string) {
	c.T.Helper()
	c.CheckThat(name+", without its value: exits 0", rerun(c) == 0)
	c.CheckThat(name+", without its value: no synced file of the skill",
		rc.NoFile(c.Path(dir+"/SKILL.md")) && rc.NoFile(c.Path(dir+"/references/conventions.md")))
}

// oneLine: the text of a file with one space for each line break and indent,
// because dprint wraps the lines of a skill.
func oneLine(path string) string { return strings.Join(strings.Fields(harness.ReadFile(path)), " ") }

// cloudflareServices: the choices of services in tools.toml of cloudflare.
func cloudflareServices(t *testing.T) []string {
	t.Helper()
	text := harness.ReadFile(filepath.Join(harness.Root, "repo/tools/cloudflare/tools.toml"))
	_, text, _ = strings.Cut(text, "\n[choices]\nservices = [\n")
	text, _, ok := strings.Cut(text, "\n]\n")
	if !ok {
		t.Fatal("tools.toml of cloudflare has no choices of services")
	}
	var names []string
	for _, l := range strings.Split(text, "\n") {
		names = append(names, strings.Trim(l, ` ",`))
	}
	return names
}

// The skills that a value selects: each comes and goes with its value.
func TestValueSkills(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "skills: effect comes and goes with skills of node", Args: realRun,
		Values: claudeValues + "\n[tools.node]\nskills = [ \"effect\" ]",
		Check: func(c *rc.Case) {
			checkSkill(c, "effect", effectSkill)
			toolsText(c, "skills = [ \"effect\" ]\n", "")
			checkSkillGone(c, "effect", effectSkill)
		}})
	rc.Run(t, rc.Spec{Name: "skills: flutter comes and goes with the tool", Args: realRun,
		Values: claudeValues + "\n[tools.flutter]",
		Change: func(c *rc.Case) { consumerFile(c, "pubspec.yaml", "name: x") },
		Check: func(c *rc.Case) {
			checkSkill(c, "flutter", flutterSkill)
			toolsText(c, "[tools.flutter]\n", "")
			checkSkillGone(c, "flutter", flutterSkill)
		}})
	rc.Run(t, rc.Spec{Name: "skills: flutter with no pubspec.yaml, no flutter skill", Args: realRun,
		Values: claudeValues + "\n[tools.flutter]",
		Check: func(c *rc.Case) {
			c.CheckThat("flutter with no pubspec.yaml: no skill", !exists(c.Path(flutterSkill)))
		}})
	rc.Run(t, rc.Spec{Name: "skills: cloudflare names only the selected services", Args: realRun,
		Values: claudeValues + "\n[tools.cloudflare]\nservices = [ \"d1\", \"r2\" ]",
		Check: func(c *rc.Case) {
			skill := c.Path(cloudflareSkill + "/SKILL.md")
			services := func() string {
				var names []string
				for _, l := range strings.Split(harness.ReadFile(skill), "\n") {
					if rest, ok := strings.CutPrefix(l, "- `"); ok {
						if name, _, ok := strings.Cut(rest, "`: "); ok {
							names = append(names, name)
						}
					}
				}
				return strings.Join(names, " ")
			}
			checkSkill(c, "cloudflare", cloudflareSkill)
			c.CheckThat("cloudflare: only d1 and r2", services() == "d1 r2")
			c.CheckThat("cloudflare: the d1 reference", notEmpty(c.Path(cloudflareSkill+"/references/d1.md")))
			c.CheckThat("cloudflare: the d1 line has the reference, the URL and the Context7 id",
				strings.Contains(oneLine(skill), " - `d1`: read `references/d1.md`, then "+
					"https://developers.cloudflare.com/d1/ (Context7 `/llmstxt/developers_cloudflare_d1_llms-full_txt`) "))
			toolsText(c, `"d1", "r2"`, `"r2"`)
			c.CheckThat("cloudflare, without d1: exits 0", rerun(c) == 0)
			c.CheckThat("cloudflare, without d1: only r2", services() == "r2")
			c.CheckThat("cloudflare, without d1: no d1 reference", rc.NoFile(c.Path(cloudflareSkill+"/references/d1.md")))
			toolsText(c, "[tools.cloudflare]\nservices = [ \"r2\" ]\n", "")
			checkSkillGone(c, "cloudflare", cloudflareSkill)
		}})
	choices := cloudflareServices(t)
	rc.Run(t, rc.Spec{Name: "skills: cloudflare has the docs of each choice of services", Args: realRun,
		Values: claudeValues + "\n[tools.cloudflare]\nservices = [ \"" + strings.Join(choices, "\", \"") + "\" ]",
		Check: func(c *rc.Case) {
			text := oneLine(c.Path(cloudflareSkill + "/SKILL.md"))
			for _, name := range choices {
				c.CheckThat("cloudflare: the docs of "+name,
					strings.Contains(text, " - `"+name+"`: read `references/"+name+".md`, then https://"))
			}
		}})
	rc.Run(t, rc.Spec{Name: "skills: a skill name that is not a choice", Code: 2, Args: realRun,
		Values:  claudeValues + "\n[tools.node]\nskills = [ \"efect\" ]",
		Message: `"efect"`,
		Check: func(c *rc.Case) {
			_, err := os.Stat(c.Path(".claude"))
			c.CheckThat("a wrong skill name: nothing written", os.IsNotExist(err))
		}})
}
