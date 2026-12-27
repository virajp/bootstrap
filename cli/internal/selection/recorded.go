package selection

import (
	"slices"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// recordedPacks gives the names of the packs list of the project <project> of
// the repo.toml values <raw>, each one time.
func recordedPacks(raw *source.Obj, project string) []string {
	ps, _ := raw.Get("projects").(*source.Obj)
	if ps == nil {
		return nil
	}
	p, _ := ps.Get(project).(*source.Obj)
	if p == nil {
		return nil
	}
	list, _ := p.Get("packs").([]any)
	var out []string
	for _, x := range list {
		if n, ok := x.(string); ok && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// projectNames gives the names of the [projects.<name>] tables of <raw>,
// sorted.
func projectNames(raw *source.Obj) []string {
	ps, _ := raw.Get("projects").(*source.Obj)
	if ps == nil {
		return nil
	}
	names := slices.Clone(ps.Keys())
	slices.Sort(names)
	return names
}

// RecordedBy gives the projects of the repo.toml values <raw> whose packs list
// has the pack <pack>, sorted.
func RecordedBy(raw *source.Obj, pack string) []string {
	var out []string
	for _, p := range projectNames(raw) {
		if slices.Contains(recordedPacks(raw, p), pack) {
			out = append(out, p)
		}
	}
	return out
}

// CheckRecorded examines the packs list of each [projects.<name>] table of the
// repo.toml values <raw>, shown as <shown>: each name is a pack of the catalog
// <idx>, or a [pack.<name>] table of the own packs <file>, shown as
// <fileShown>, also one that is not valid. It reads the own packs only for a
// name that the catalog does not have; a file that does not parse is then the
// error. The error holds a message (code 2) for each wrong name of a project.
func CheckRecorded(idx *source.Index, raw *source.Obj, shown, file, fileShown string) error {
	var catalog *source.Packs
	var own *source.Obj
	var probs []*fail.Error
	for _, p := range projectNames(raw) {
		for _, n := range recordedPacks(raw, p) {
			if catalog == nil {
				var err error
				if catalog, err = idx.Source.ReadPacks(); err != nil {
					return err
				}
			}
			if catalog.HasPack(n) {
				continue
			}
			if own == nil {
				f, err := source.ReadOwnFile(file, fileShown)
				if err != nil {
					return err
				}
				if own, _ = f.Get("pack").(*source.Obj); own == nil {
					own = source.NewObj()
				}
			}
			if _, ok := own.Get(n).(*source.Obj); !ok {
				probs = append(probs, usage("[projects.%s].packs in %s names %s, which is not a pack of bootstrap or of this repository - remove it, or add the own pack", p, shown, source.ShowName(n)))
			}
		}
	}
	return source.Problems(probs)
}
