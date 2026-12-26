package files

import (
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

const (
	gcloudSkill     = ".claude/skills/gcloud"
	firebaseSkill   = ".claude/skills/firebase"
	auditStoreSkill = ".claude/skills/audit-store"
	androidSkill    = ".claude/skills/android"
	composeSkill    = ".claude/skills/compose"
	swiftSkill      = ".claude/skills/swift"
	swiftuiSkill    = ".claude/skills/swiftui"
)

// refs tells whether the skill in <dir> has each reference file of <has> and
// none of <lacks>.
func refs(c *rc.Case, dir string, has, lacks []string) bool {
	for _, r := range has {
		if !notEmpty(c.Path(dir + "/references/" + r + ".md")) {
			return false
		}
	}
	for _, r := range lacks {
		if !rc.NoFile(c.Path(dir + "/references/" + r + ".md")) {
			return false
		}
	}
	return true
}

// The skills of the stack packs: gcloud beside firebase, audit-store with
// each datastore, and the conditions of compose and swiftui.
func TestStackSkills(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "stack skills: gcloud with firebase, as gcp-cloud-sql gives them", Args: realRun,
		Values: claudeValues + "\n[tools.gcloud]\nservices = [ \"cloud-sql\" ]\n[tools.firebase]\nservices = [ \"auth\", \"storage\" ]",
		Check: func(c *rc.Case) {
			checkSkill(c, "gcloud", gcloudSkill)
			checkSkill(c, "firebase", firebaseSkill)
			c.CheckThat("gcloud: only the cloud-sql reference",
				refs(c, gcloudSkill, []string{"cloud-sql"}, []string{"cloud-run", "gke"}))
			c.CheckThat("firebase: only the auth and storage references",
				refs(c, firebaseSkill, []string{"auth", "storage"}, []string{"firestore", "messaging"}))
			toolsText(c, "[tools.firebase]\nservices = [ \"auth\", \"storage\" ]\n", "")
			checkSkillGone(c, "firebase", firebaseSkill)
			c.CheckThat("gcloud stays without firebase", notEmpty(c.Path(gcloudSkill+"/SKILL.md")))
		}})
	for _, d := range []struct{ value, has, lacks string }{
		{"d1", "## D1", "## PostgreSQL"},
		{"postgres", "## PostgreSQL", "## D1"},
	} {
		rc.Run(t, rc.Spec{Name: "stack skills: audit-store with the datastore " + d.value, Args: realRun,
			Values: claudeValues + "\n[tools.audit-store]\ndatastore = \"" + d.value + "\"",
			Check: func(c *rc.Case) {
				checkSkill(c, "audit-store", auditStoreSkill)
				text := harness.ReadFile(c.Path(auditStoreSkill + "/SKILL.md"))
				c.CheckThat("audit-store "+d.value+": only its part",
					rc.FileHas(c.Path(auditStoreSkill+"/SKILL.md"), d.has) && !strings.Contains(text, d.lacks))
			}})
	}
	rc.Run(t, rc.Spec{Name: "stack skills: compose comes and goes with skills of android", Args: realRun,
		Values: claudeValues + "\n[tools.android]\nskills = [ \"compose\" ]",
		Change: func(c *rc.Case) { consumerFile(c, "settings.gradle.kts", `rootProject.name = "x"`) },
		Check: func(c *rc.Case) {
			checkSkill(c, "android", androidSkill)
			checkSkill(c, "compose", composeSkill)
			toolsText(c, "skills = [ \"compose\" ]\n", "")
			checkSkillGone(c, "compose", composeSkill)
			c.CheckThat("android stays without compose", notEmpty(c.Path(androidSkill+"/SKILL.md")))
		}})
	rc.Run(t, rc.Spec{Name: "stack skills: android with no Gradle settings, no android skill", Args: realRun,
		Values: claudeValues + "\n[tools.android]",
		Check: func(c *rc.Case) {
			c.CheckThat("android with no settings.gradle: no skill", !exists(c.Path(androidSkill)))
			c.CheckThat("android without compose: no compose skill", !exists(c.Path(composeSkill)))
		}})
	rc.Run(t, rc.Spec{Name: "stack skills: swiftui comes and goes with skills of swift", Args: realRun,
		Values: claudeValues + "\n[tools.swift]\nskills = [ \"swiftui\" ]",
		Check: func(c *rc.Case) {
			checkSkill(c, "swift", swiftSkill)
			checkSkill(c, "swiftui", swiftuiSkill)
			toolsText(c, "skills = [ \"swiftui\" ]\n", "")
			checkSkillGone(c, "swiftui", swiftuiSkill)
			c.CheckThat("swift stays without swiftui", notEmpty(c.Path(swiftSkill+"/SKILL.md")))
		}})
}
