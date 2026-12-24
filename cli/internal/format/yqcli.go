package format

import "regexp"

// YQ runs `yq <args>` (the eval command of the yq CLI) in the same process,
// as `_se_yq` of `common` runs it. It gives stdout, stderr and the error (nil
// when the exit code is 0). Only one call runs at a time.
func YQ(args ...string) (stdout, stderr string, err error) {
	r, err := yq(nil, "eval", args...)
	return r.stdout, r.stderr, err
}

var (
	// reTOMLToken is a string or a comment of the TOML that yq writes: each
	// string is a basic string on one line.
	reTOMLToken = regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"|#[^\n]*`)
	reGoEscape  = regexp.MustCompile(`\\(?:x[0-9a-f]{2}|.)`)
)

// TOMLEscapes changes the escapes of Go that yq writes into its TOML text
// <out>, and that TOML 1.0 does not have, for example \x1b, to \u escapes.
func TOMLEscapes(out string) string {
	return reTOMLToken.ReplaceAllStringFunc(out, func(t string) string {
		if t[0] == '#' {
			return t
		}
		return reGoEscape.ReplaceAllStringFunc(t, func(e string) string {
			switch e[1] {
			case 'a':
				return `\u0007`
			case 'v':
				return `\u000b`
			case 'x':
				return `\u00` + e[2:]
			}
			return e
		})
	})
}
