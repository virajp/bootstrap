package tasks

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// fakeCommand writes the script <body> as the command <name> in the folder
// bin of the case, and gives an environment that finds it first.
//
// The real command can deploy or download, so the case stops here unless a
// uv script, which runs as the task runs, finds the mise shim and gets the
// fake from `mise x --`. For the same reason a case runs the task file
// directly, not with `mise run`: mise puts the tools of the mise config of the
// consumer, and so an installed cf, before the fake on PATH.
func fakeCommand(c *rc.Case, name, body string) []string {
	c.T.Helper()
	bin := filepath.Join(c.Dir, "bin")
	fake := filepath.Join(bin, name)
	harness.WriteFile(c.T, fake, "#!/bin/bash\n"+body)
	if err := os.Chmod(fake, 0o755); err != nil {
		c.T.Fatal(err)
	}
	env := harness.SetEnv(harness.Env(), "MISE_PROJECT_ROOT="+c.Consumer, "NODE_ENV=development")
	env = harness.SetEnv(env, "PATH="+bin+string(os.PathListSeparator)+harness.GetEnv(env, "PATH"))
	probe := filepath.Join(c.Dir, "probe.py")
	harness.WriteFile(c.T, probe, harness.Lines("#!/usr/bin/env -S uv run --script", "# /// script",
		`# requires-python = ">=3.11"`, "# dependencies = []", "# ///", "import shutil", "import subprocess",
		`print(shutil.which("mise"), flush=True)`,
		`subprocess.run(["mise", "x", "--", "env", "NODE_ENV=production", "/bin/bash", "-c", "command -v `+name+`"], check=True)`))
	which := &harness.Cmd{Dir: c.Consumer, Env: env, Args: pyTask(c.T, probe)}
	want := harness.Lines(filepath.Join(harness.ShimDir, "mise"), fake)
	if code, out := which.Run(); code != 0 || !strings.HasSuffix(out, want) {
		c.T.Fatalf("%s is not the fake: code %d, %s", name, code, out)
	}
	return env
}

// projectTask runs the task file p/web/<task>.py of the consumer as its
// shebang does, and gives its exit code and its output.
func projectTask(c *rc.Case, task string, env []string) (int, string) {
	c.T.Helper()
	cmd := &harness.Cmd{Dir: c.Consumer, Env: env, Args: pyTask(c.T, c.Path(".config/mise/tasks/p/web/"+task+".py"))}
	return cmd.Run()
}

func webValues(tool, list string) string {
	return "environments = [ \"dev\" ]\n[projects.web]\nfolder = \"apps/web\"\n[tools." + tool + "]\n" + list + " = [ \"web\" ]"
}

// p:<project>:deploy with a fake cf: it needs cloudflare.config.ts, sets
// NODE_ENV=production inside mise x, runs in the folder of the project, and
// gives the flags and the exit code of cf unchanged.
func TestDeployTask(t *testing.T) {
	const fakeCf = `printf '%s|%s|%s\n' "$NODE_ENV" "$(pwd -P)" "$*" >> "$CF_LOG"
exit "${CF_EXIT:-0}"
`
	rc.Run(t, rc.Spec{Name: "deploy: a fake cf", Values: webValues("cloudflare", "deploy"),
		Change: func(c *rc.Case) { harness.WriteFile(c.T, c.Path("apps/web/wrangler.jsonc"), "{}\n") },
		Call:   func(c *rc.Case) int { return c.Synced() },
		Check: func(c *rc.Case) {
			calls := filepath.Join(c.Dir, "cf.log")
			env := harness.SetEnv(fakeCommand(c, "cf", fakeCf), "CF_LOG="+calls)
			folder, err := filepath.EvalSymlinks(c.Path("apps/web"))
			if err != nil {
				c.T.Fatal(err)
			}
			check := func(name string, code, want int, out string, ok bool) {
				c.T.Helper()
				harness.Check(c.T, name, code == want && ok, out+"\ncf:\n"+harness.ReadFile(calls))
			}

			code, out := projectTask(c, "deploy", env)
			check("deploy, only a wrangler config: stops with code 1 and names cf migrate", code, 1, out,
				strings.Contains(out, "No cloudflare.config.ts in apps/web.") && strings.Contains(out, "cf migrate"))
			check("deploy, only a wrangler config: cf does not run", code, 1, out, rc.NoFile(calls))

			harness.WriteFile(c.T, c.Path("apps/web/cloudflare.config.ts"), "export default {}\n")
			code, out = projectTask(c, "deploy", env)
			check("deploy: cf runs in the folder, with NODE_ENV=production", code, 0, out,
				harness.ReadFile(calls) == "production|"+folder+"|deploy\n")

			_ = os.Remove(calls)
			code, out = projectTask(c, "deploy", harness.SetEnv(env, "usage_mode=staging", "usage_dry_run=true"))
			check("deploy: the flags go to cf", code, 0, out,
				harness.ReadFile(calls) == "production|"+folder+"|deploy --mode staging --dry-run\n")

			code, out = projectTask(c, "deploy", harness.SetEnv(env, "CF_EXIT=7"))
			check("deploy: the exit code of cf", code, 7, out, true)
		}})
}

// pngPixel: a PNG of one pixel.
const pngPixel = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

// p:<project>:icons with a fake npx, which writes a small PNG with the size
// and the input SVG at its end.
func TestIconsTask(t *testing.T) {
	const svg = `<svg><rect width="64" rx="12" ry='12'/><ellipse rx="3" ry="4"/></svg>`
	const square = `<svg><rect width="64" rx="0" ry="0"/><ellipse rx="3" ry="4"/></svg>`
	const fakeNpx = `echo "$*" >> "$NPX_LOG"
while [ $# -gt 0 ]; do
  case $1 in
    --input) input=$2 ;;
    --output) output=$2 ;;
    resize) size=$2x$3 ;;
  esac
  shift
done
if [ -n "${NPX_EXIT:-}" ]; then exit "$NPX_EXIT"; fi
{ cat "$NPX_PNG"; printf '%s ' "$size"; cat "$input"; } > "$output"
`
	pixel, err := base64.StdEncoding.DecodeString(pngPixel)
	if err != nil {
		t.Fatal(err)
	}
	icons := []string{"favicon.ico", "apple-touch-icon.png", "icon-192.png", "icon-512.png"}
	rc.Run(t, rc.Spec{Name: "icons: a fake npx", Values: webValues("node", "icons"),
		Change: func(c *rc.Case) { harness.WriteFile(c.T, c.Path("apps/web/README.md"), "# web\n") },
		Call:   func(c *rc.Case) int { return c.Synced() },
		Check: func(c *rc.Case) {
			calls, png := filepath.Join(c.Dir, "npx.log"), filepath.Join(c.Dir, "pixel.png")
			harness.WriteFile(c.T, png, string(pixel))
			env := harness.SetEnv(fakeCommand(c, "npx", fakeNpx), "NPX_LOG="+calls, "NPX_PNG="+png)
			public := func(name string) string { return c.Path("apps/web/public/" + name) }
			none := func() bool {
				for _, name := range icons {
					if !rc.NoFile(public(name)) {
						return false
					}
				}
				return true
			}
			image := func(size, source string) string { return string(pixel) + size + "x" + size + " " + source }
			check := func(name string, ok bool, out string) {
				c.T.Helper()
				harness.Check(c.T, name, ok, out+"\nnpx:\n"+harness.ReadFile(calls))
			}

			code, out := projectTask(c, "icons", env)
			check("icons, no favicon.svg: stops with code 1 and names the file",
				code == 1 && strings.Contains(out, "apps/web/public/brand/favicon.svg does not exist") && rc.NoFile(calls), out)

			harness.WriteFile(c.T, public("brand/favicon.svg"), svg)
			code, out = projectTask(c, "icons", harness.SetEnv(env, "NPX_EXIT=5"))
			check("icons, npx fails: its exit code and no icon", code == 5 && none(), out)

			_ = os.Remove(calls)
			code, out = projectTask(c, "icons", env)
			check("icons: exits 0", code == 0, out)
			log := harness.ReadFile(calls)
			check("icons: six calls of sharp-cli@6", strings.Count(log, "\n") == 6 && strings.Count(log, " --yes sharp-cli@6 ") == 6, out)
			check("icons: icon-192.png", harness.ReadFile(public("icon-192.png")) == image("192", svg), out)
			check("icons: icon-512.png", harness.ReadFile(public("icon-512.png")) == image("512", svg), out)
			check("icons: apple-touch-icon.png has square corners, and the ellipse stays",
				harness.ReadFile(public("apple-touch-icon.png")) == image("180", square), out)
			check("icons: favicon.ico has the images 16, 32 and 48", harness.ReadFile(public("favicon.ico")) ==
				icoOf([]int{16, 32, 48}, []string{image("16", svg), image("32", svg), image("48", svg)}), out)
			check("icons: the source stays", harness.ReadFile(public("brand/favicon.svg")) == svg, out)
		}})
}

// icoOf gives the .ico file with the PNG images <images> of <sizes> pixels.
func icoOf(sizes []int, images []string) string {
	var head bytes.Buffer
	le := func(v any) { _ = binary.Write(&head, binary.LittleEndian, v) }
	le([]uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, size := range sizes {
		le([]uint8{uint8(size), uint8(size), 0, 0})
		le([]uint16{1, 32})
		le([]uint32{uint32(len(images[i])), uint32(offset)})
		offset += len(images[i])
	}
	return head.String() + strings.Join(images, "")
}
