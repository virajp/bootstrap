package migrate

import (
	"os"
	"path/filepath"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/tmpl"
)

// Prompt renders the prompt template of the side,
// <clone>/<side>/migrations/prompt.md.tmpl, with the template engine of the
// catalog files and the context .items (the items in the order of the
// steps), .clone, .command (the migrate command of the side) and .root (the
// folder in which the AI runs bootstrap toml) (D12, D36). A missing template
// is a catalog error (code 2).
func Prompt(clone, side, command, root string, items []Item) (string, error) {
	p := filepath.Join(clone, side, "migrations", promptName)
	src, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return "", fail.New(fail.Usage, "the clone has no %s/migrations/%s", side, promptName)
	}
	if err != nil {
		return "", fail.Wrap(fail.Other, err, "cannot read %s", p)
	}
	// Each item has each key, so a template reads key and instruction with
	// no default.
	list := make([]any, len(items))
	for i, it := range items {
		list[i] = map[string]any{
			"step": it.Step, "id": it.ID, "file": it.File, "key": it.Key,
			"question": it.Question, "instruction": it.Instruction,
		}
	}
	ctx := map[string]any{"items": list, "clone": clone, "command": command, "root": root}
	out, err := tmpl.Render(rel(clone, p), src, ctx, nil)
	if err != nil {
		return "", fail.New(fail.Usage, "cannot render %s: %s", rel(clone, p), tmpl.Message(err))
	}
	return string(out), nil
}
