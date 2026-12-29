package tui

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The questions form (screen 7 of the design): a modal dialog with one field
// for each question of a tool, the note under a question, "optional" next
// to an optional field, the line of a group, and the buttons Accept and
// Cancel. A field starts with the current answer, else with the output of
// the detect command of its question; an example shows dim in an empty
// field. A detect with 2 or more candidates shows the label of the
// candidate under the field: ctrl+n and ctrl+p put the next and the
// previous candidate in the field. Accept puts the answers on the change list; nothing is written
// before Apply (ruling 36).
//
// A form can also have a field for a pick of a { from } choice: its candidates
// are the tools that give the choice, and Accept takes only one of them. The form
// of e has a typed field for each other key of its tool (field.go, toolkeys.go).

// The widths of the form.
const (
	formW  = 86 // The dialog.
	fieldW = 62 // The text of a field.
)

// The line of a field that has no answer, and the reason of a refused
// Accept (ruling 43).
const needText = "An answer is necessary"

// formField is one field of the form: its question, its pick or its key, and its
// text.
type formField struct {
	// q is the question. For a pick, it has only the tool, the key and the
	// label, and for a key only the label.
	q      questions.Question
	pick   *pickField // The pick of the field, or nil.
	key    *keyField  // The key of the field with its type, or nil.
	in     textinput.Model
	tag    string // The tag next to the field: optional, detected or empty.
	detect string // The first candidate of the detect command, or empty.
	// cands are the candidates of the detect; cand is the one in the field,
	// or -1 after an edit.
	cands []questions.Candidate
	cand  int
	// refused is the reason of a refused Accept, which the field shows, or "".
	refused string
}

// keyField is the key of a field that is not a question and not a pick.
type keyField struct {
	typ fieldType
	// head is the heading line above the field, or "".
	head string
	// notes are the dim lines under the label: the type and the default, and the
	// file that wins over the value.
	notes []string
	start string // The text of the field at the start.
	// set puts the value on the change list. With <there> false, the text is
	// empty: the key is not set.
	set func(m *Model, v any, there bool)
}

// pickField is the pick of a field, before the text of the field.
type pickField struct {
	values.Pick
	// must: Accept refuses an empty text.
	must bool
}

// note gives the line under the label of a wrong pick, or "".
func (p *pickField) note() string {
	switch {
	case !p.Wrong():
		return ""
	case len(p.Candidates) == 0:
		return "No selected tool gives " + p.From
	}
	return wrongPick(p.Pick)
}

// refuse gives the reason why Accept refuses the text <v>, or "": a text must
// be a candidate.
func (p *pickField) refuse(v string) string {
	switch {
	case v == "" && !p.must, slices.Contains(p.Candidates, v):
		return ""
	case len(p.Candidates) == 0:
		return "Leave it empty"
	}
	return "Give one of: " + strings.Join(p.Candidates, ", ")
}

// wrongPick tells why the pick <pk> is wrong.
func wrongPick(pk values.Pick) string {
	return pk.Tool + " is not one of the tools that give " + pk.From
}

// form is the questions form of one tool. focus is a field, or the button
// Accept (len(fields)) or Cancel (len(fields)+1).
type form struct {
	title  string
	tool   string
	fields []formField
	focus  int
	// accept puts the texts of the form on the change list. On an error the form
	// stays open and shows it above its buttons, as bad. nil accepts each text.
	accept func(m *Model) error
	bad    string
	// done takes the answers of an Accept; cancel follows a Cancel.
	done   func(m *Model, answers []core.Answer) tea.Cmd
	cancel func(m *Model) tea.Cmd
}

// newForm gives the form of the questions <qs> of <tool>. <current> gives
// the start text of a question that has one.
func (m *Model) newForm(title, tool string, qs []questions.Question, current func(questions.Question) (string, bool)) *form {
	f := &form{title: title, tool: tool}
	dir := m.opt.Side.Home()
	for _, q := range qs {
		in := newInput()
		fd := formField{q: q, cand: -1}
		v, ok := current(q)
		cs := questions.Candidates(q, dir)
		if len(cs) >= 2 {
			fd.cands = cs
			if !ok {
				fd.cand = 0
			}
		}
		if p, from := questions.Proposal(q, cs); from == "detect" {
			fd.detect = p
			if !ok {
				v = p
			}
		} else if from == "example" {
			in.Placeholder = "example: " + p
		}
		in.SetValue(v)
		in.CursorEnd()
		fd.in = in
		fd.setTag()
		f.fields = append(f.fields, fd)
	}
	f.setFocus(0)
	return f
}

// newInput gives the text input of a field.
func newInput() textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.SetWidth(fieldW)
	return in
}

// addPick adds the field of the pick <p> at the end of the form <f>. The field
// starts with the text <start>.
func (m *Model) addPick(f *form, p pickField, start string) {
	fd := formField{
		q:    questions.Question{Tool: p.Owner, Key: p.Key, Text: "Which tool is the default for " + p.Key + "?"},
		pick: &p,
		in:   newInput(),
		cand: slices.Index(p.Candidates, start),
	}
	for _, c := range p.Candidates {
		label := c
		if mf := m.manifest(c); mf != nil && mf.Summary != "" {
			label = mf.Summary
		}
		fd.cands = append(fd.cands, questions.Candidate{Value: c, Label: label})
	}
	fd.in.SetValue(start)
	fd.in.CursorEnd()
	fd.setTag()
	f.fields = append(f.fields, fd)
	f.setFocus(0)
}

// addKey adds the field of the key <name> at the end of the form <f>.
func (f *form) addKey(name string, k keyField) {
	fd := formField{q: questions.Question{Text: name}, key: &k, in: newInput(), cand: -1}
	fd.in.SetValue(k.start)
	fd.in.CursorEnd()
	fd.setTag()
	f.fields = append(f.fields, fd)
	f.setFocus(0)
}

// changed tells if the text of the key of the field <i> is not the one of the
// start.
func (f *form) changed(i int) bool {
	k := f.fields[i].key
	return k != nil && f.value(i) != k.start
}

// keysChanged tells if the text of a key changed.
func (f *form) keysChanged() bool {
	for i := range f.fields {
		if f.changed(i) {
			return true
		}
	}
	return false
}

// moves tells if ctrl+n and ctrl+p move through the candidates of the field:
// a question needs 2 or more, a pick 1.
func (fd *formField) moves() bool {
	return len(fd.cands) >= 2 || fd.pick != nil && len(fd.cands) > 0
}

// setTag sets the tag of the text of the field: optional for an optional
// question, detected for the value of a candidate, empty for no text, not set
// for a key with no text, else no tag. The candidate of a pick is not a detected
// value.
func (fd *formField) setTag() {
	v := strings.TrimSpace(fd.in.Value())
	isValue := func(c questions.Candidate) bool { return c.Value == v }
	switch {
	case fd.key != nil:
		fd.tag = ""
		if v == "" {
			fd.tag = "not set"
		}
	case fd.pick != nil && !fd.pick.must, fd.q.Optional:
		fd.tag = "optional"
	case v == "":
		fd.tag = "empty"
	case fd.pick != nil:
		fd.tag = ""
	case v == fd.detect || slices.ContainsFunc(fd.cands, isValue):
		fd.tag = "detected"
	default:
		fd.tag = ""
	}
}

// setFocus moves the focus to <i>: a field, Accept or Cancel.
func (f *form) setFocus(i int) {
	n := len(f.fields) + 2
	f.focus = (i%n + n) % n
	for k := range f.fields {
		if k == f.focus {
			f.fields[k].in.Focus()
		} else {
			f.fields[k].in.Blur()
		}
	}
}

// value gives the text of field <i>, without the spaces at its ends.
func (f *form) value(i int) string { return strings.TrimSpace(f.fields[i].in.Value()) }

// body gives the lines of the dialog, and the first line of each field.
func (f *form) body() ([]line, []int) {
	var out []line
	starts := make([]int, len(f.fields))
	groups := map[string]bool{}
	for i, fd := range f.fields {
		q := fd.q
		if q.Group != "" && !groups[q.Group] {
			groups[q.Group] = true
			n := 0
			for _, o := range f.fields {
				if o.q.Group == q.Group {
					n++
				}
			}
			out = append(out, line{styled(fmt.Sprintf("At least one of these %d answers is necessary.", n), stLock)}, line{})
		}
		if fd.key != nil && fd.key.head != "" {
			out = append(out, line{styled(fd.key.head, stHead)}, line{})
		}
		starts[i] = len(out)
		for _, l := range wrap(q.Text, formW-5) {
			out = append(out, line{text(l)})
		}
		if fd.key != nil {
			for _, n := range fd.key.notes {
				for _, l := range wrap(n, formW-5) {
					out = append(out, line{styled(l, stDim)})
				}
			}
		}
		if fd.pick != nil {
			for _, l := range wrap(fd.pick.note(), formW-5) {
				out = append(out, line{styled(l, stLock)})
			}
		}
		out = append(out, f.fieldLine(i))
		if fd.moves() {
			label := plural(len(fd.cands), "candidate") + " · ctrl+n next"
			if fd.cand >= 0 {
				label = fmt.Sprintf("%d/%d · %s", fd.cand+1, len(fd.cands), fd.cands[fd.cand].Label)
			}
			out = append(out, line{styled(fit(label, formW-5), stDim)})
		}
		for _, l := range wrap(fd.refused, formW-5) {
			out = append(out, line{styled(l, stRemove)})
		}
		for _, l := range wrap(q.Note, formW-5) {
			out = append(out, line{styled(l, stLock)})
		}
		out = append(out, line{})
	}
	return out, starts
}

// fieldLine gives the line of the text of field <i> with its tag. The
// field with the focus has the background of the cursor and the caret ▏,
// and shows its example dim after the caret when it is empty.
func (f *form) fieldLine(i int) line {
	fd := f.fields[i]
	tag := styled(fd.tag, stDim)
	v := fd.in.Value()
	if i != f.focus {
		if v == "" {
			return line{styled(fit(fd.in.Placeholder, fieldW), stDim), text(" "), tag}
		}
		return line{text(fit(v, fieldW)), text(" "), tag}
	}
	if v == "" && fd.in.Placeholder != "" {
		return line{styled("▏", stButton), styled(fit(fd.in.Placeholder, fieldW-1), stDim.Background(colCursor)), text(" "), tag}
	}
	r := []rune(v)
	pos := min(fd.in.Position(), len(r))
	before := showText(string(r[:pos]))
	shown := before + "▏" + showText(string(r[pos:]))
	pos = len([]rune(before))
	// A long text shows the part before the caret.
	if s := []rune(shown); len(s) > fieldW {
		start := max(0, min(pos+1-fieldW, len(s)-fieldW))
		shown = string(s[start : start+fieldW])
	}
	return line{styled(fit(shown, fieldW), stButton), text(" "), tag}
}

// buttons gives the line of the buttons Accept and Cancel.
func (f *form) buttons() line {
	n := len(f.fields)
	return line{text(" "), button("Accept", f.focus == n || f.focus < n), text("   "), button("Cancel", f.focus == n+1)}
}

// button gives the button <label>; <on> shows it with the background of
// the cursor.
func button(label string, on bool) seg {
	if on {
		return styled(" "+label+" ", stButton)
	}
	return text(" " + label + " ")
}

// check tells if Accept can take the answers: each necessary field has a
// text, each group has one text in the form or one answer outside it, and the
// text of each pick is good. It marks each field that it refuses, and moves
// the focus to the first one.
func (f *form) check(m *Model) bool {
	first := -1
	for i, fd := range f.fields {
		q := fd.q
		refused := ""
		switch {
		case fd.key != nil:
			if f.changed(i) && f.value(i) != "" {
				_, refused = fd.key.typ.value(f.value(i))
			}
		case fd.pick != nil:
			refused = fd.pick.refuse(f.value(i))
		case q.Group != "" && !f.groupFilled(m, q), q.Group == "" && !q.Optional && f.value(i) == "":
			refused = needText
		}
		f.fields[i].refused = refused
		if refused != "" && first < 0 {
			first = i
		}
	}
	if first >= 0 {
		f.setFocus(first)
		return false
	}
	return true
}

// groupFilled tells if the group of <q> has a text in the form, or an answer
// that is not empty outside the form.
func (f *form) groupFilled(m *Model, q questions.Question) bool {
	var in []string
	for i, fd := range f.fields {
		if fd.q.Group == q.Group && fd.q.Tool == q.Tool {
			in = append(in, fd.q.Name())
			if f.value(i) != "" {
				return true
			}
		}
	}
	for _, o := range questions.Members(questions.Of(m.sel().Idx, []string{q.Tool}), q) {
		if slices.Contains(in, o.Name()) {
			continue
		}
		if v, ok := m.outside(o); ok && v != "" {
			return true
		}
	}
	return false
}

// outside gives the answer of <q> outside the form. In the review of a sync or
// of a migration, no answer of the change list counts.
func (m *Model) outside(q questions.Question) (string, bool) {
	r := m.review
	if r == nil || r.kind == ofList {
		return m.answerOf(q)
	}
	for _, a := range r.answers {
		if a.Name == q.Name() {
			return a.Value, true
		}
	}
	return m.fileAnswer(q)
}

// answers gives the answers of the questions of the form.
func (f *form) answers() []core.Answer {
	var out []core.Answer
	for i, fd := range f.fields {
		if fd.pick == nil && fd.key == nil {
			out = append(out, core.Answer{Name: fd.q.Name(), Value: f.value(i)})
		}
	}
	return out
}

// picks gives the answers of the picks of the form, also the empty ones.
func (f *form) picks() []core.PickAnswer {
	var out []core.PickAnswer
	for i, fd := range f.fields {
		if fd.pick != nil {
			out = append(out, core.PickAnswer{Tool: fd.pick.Owner, Key: fd.pick.Key, Value: f.value(i)})
		}
	}
	return out
}

// showForm shows the form <f> as the modal dialog, with the field of the
// focus in view.
func (m *Model) showForm(f *form) {
	body, starts := f.body()
	top := 0
	if m.modal != nil && m.form == f {
		top = m.modal.top
	}
	d := &modal{
		title:   f.title,
		width:   formW,
		body:    body,
		buttons: f.buttons(),
		keys:    "tab next field  ctrl+n candidate  shift ↑↓ scroll  enter accept  esc cancel",
		onKey:   func(m *Model, k tea.KeyPressMsg) tea.Cmd { return m.formKey(f, k) },
	}
	if f.bad != "" {
		for _, l := range wrap(f.bad, formW-5) {
			d.notes = append(d.notes, line{styled(l, stRemove)})
		}
	}
	d.top = top
	if f.focus < len(f.fields) {
		first := starts[f.focus]
		last := len(body)
		if f.focus+1 < len(starts) {
			last = starts[f.focus+1]
		}
		if last > d.top+d.rows() {
			d.top = last - d.rows()
		}
		if first < d.top {
			d.top = first
		}
	}
	d.scroll(0)
	m.form, m.modal = f, d
}

// formKey handles a key of the form <f>.
func (m *Model) formKey(f *form, k tea.KeyPressMsg) tea.Cmd {
	n := len(f.fields)
	switch k.String() {
	case "esc", "ctrl+c":
		m.form, m.modal = nil, nil
		return f.cancel(m)
	case "tab", "down":
		f.setFocus(f.focus + 1)
	case "shift+tab", "up":
		f.setFocus(f.focus - 1)
	case "shift+up":
		m.modal.scroll(-1)
		return nil
	case "shift+down":
		m.modal.scroll(1)
		return nil
	case "enter":
		if f.focus == n+1 {
			m.form, m.modal = nil, nil
			return f.cancel(m)
		}
		f.bad = ""
		if !f.check(m) {
			break
		}
		if f.accept != nil {
			if err := f.accept(m); err != nil {
				f.bad = err.Error()
				break
			}
		}
		m.form, m.modal = nil, nil
		return f.done(m, f.answers())
	case "ctrl+n", "ctrl+p":
		forward := k.String() == "ctrl+n"
		switch {
		case f.focus >= n:
		case f.fields[f.focus].key != nil:
			f.nextChoice(f.focus, forward)
		case f.fields[f.focus].moves():
			f.nextCandidate(f.focus, forward)
		}
	case "left", "right":
		if f.focus >= n {
			f.setFocus(n + (f.focus-n+1)%2)
			break
		}
		return m.formInput(f, k)
	default:
		if f.focus < n {
			return m.formInput(f, k)
		}
	}
	m.showForm(f)
	return nil
}

// nextCandidate puts the next (or, with <forward> false, the previous)
// candidate of field <i> in the field.
func (f *form) nextCandidate(i int, forward bool) {
	fd := &f.fields[i]
	n := len(fd.cands)
	switch {
	case fd.cand < 0 && forward:
		fd.cand = 0
	case fd.cand < 0:
		fd.cand = n - 1
	case forward:
		fd.cand = (fd.cand + 1) % n
	default:
		fd.cand = (fd.cand - 1 + n) % n
	}
	fd.in.SetValue(fd.cands[fd.cand].Value)
	fd.in.CursorEnd()
	fd.refused = ""
	fd.tag = "detected"
	if fd.pick != nil {
		fd.setTag()
	}
}

// nextChoice puts the next (or, with <forward> false, the previous) choice of the
// key of field <i> in the field.
func (f *form) nextChoice(i int, forward bool) {
	fd := &f.fields[i]
	fd.in.SetValue(fd.key.typ.next(fd.in.Value(), forward))
	fd.in.CursorEnd()
	fd.refused, f.bad = "", ""
	fd.setTag()
}

// formInput gives the message <msg> to the field with the focus.
func (m *Model) formInput(f *form, msg tea.Msg) tea.Cmd {
	if f.focus >= len(f.fields) {
		return nil
	}
	fd := &f.fields[f.focus]
	before := fd.in.Value()
	var cmd tea.Cmd
	fd.in, cmd = fd.in.Update(msg)
	if fd.in.Value() != before {
		fd.cand = -1
		fd.setTag()
		f.bad = ""
		if fd.pick != nil || fd.key != nil {
			fd.refused = ""
		}
	}
	if f.value(f.focus) != "" {
		fd.refused = ""
	}
	m.showForm(f)
	return cmd
}

// The answers of the change list.

// answerOf gives the answer of <q>: on the change list, else in the files.
func (m *Model) answerOf(q questions.Question) (string, bool) {
	for i := len(m.list.Answers) - 1; i >= 0; i-- {
		if a := m.list.Answers[i]; a.Name == q.Name() {
			return a.Value, true
		}
	}
	if v, ok := packAnswer(m.effect(), q.Name()); ok {
		return v, true
	}
	return m.fileAnswer(q)
}

// fileAnswer gives the answer of <q> in the files.
func (m *Model) fileAnswer(q questions.Question) (string, bool) {
	return answerText(questions.Answer(m.sel().User, m.sel().Over, q))
}

// answerText gives the text of the answer <v> of a file. <ok> tells if the file
// has it.
func answerText(v any, ok bool) (string, bool) {
	if !ok {
		return "", false
	}
	if s, isText := v.(string); isText {
		return s, true
	}
	return fmt.Sprint(v), true
}

// inFiles tells if the answer <a> changes nothing: it is the answer of the
// files, or the value of the values file below an override.
func (m *Model) inFiles(a core.Answer) bool {
	q := questionOf(questions.Of(m.state.Sel.Idx, []string{answerTool(a)}), a.Name)
	if v, ok := m.fileAnswer(q); ok && v == a.Value {
		return true
	}
	v, ok := answerText(questions.Answer(m.state.Sel.User, nil, q))
	return ok && v == a.Value
}

// packAnswer gives the value that a pack of the effect <eff> writes for the
// question <name>.
func packAnswer(eff *core.Effect, name string) (string, bool) {
	for _, v := range eff.Values {
		if v.Tool+"."+v.Key != name {
			continue
		}
		if s, isText := v.Value.(string); isText {
			return s, true
		}
		return fmt.Sprint(v.Value), true
	}
	return "", false
}

// given gives the answers of the change list by the name of their question.
func (m *Model) given() map[string]string {
	out := map[string]string{}
	for _, a := range m.list.Answers {
		out[a.Name] = a.Value
	}
	return out
}

// setAnswers puts the answers <answers> of the form of a select or of Apply on
// the change list. The ones of a tool that an item adds win over the answers of
// e, and they leave when no item of the list adds their tool any more (D26).
// The other ones, which Apply asked for a tool of the files, are as the answers
// of e. An answer that changes nothing stays here, so that Apply does not ask it
// again.
func (m *Model) setAnswers(answers []core.Answer) {
	for _, a := range answers {
		list := &m.mine
		if m.effect().Added[answerTool(a)] {
			list = &m.asked
		}
		*list = withAnswers(*list, []core.Answer{a})
	}
	m.mergeAnswers()
	m.syncEdits()
}

// editAnswers puts the answers <answers> of e on the change list, in place of
// each answer of the same questions. They stay while their tool is selected.
func (m *Model) editAnswers(answers []core.Answer) {
	m.mine = withAnswers(m.mine, answers)
	m.asked = slices.DeleteFunc(m.asked, func(o core.Answer) bool {
		return slices.ContainsFunc(answers, func(a core.Answer) bool { return a.Name == o.Name })
	})
	m.dropSame()
	m.mergeAnswers()
	m.syncEdits()
}

// withAnswers gives the answers <list> with <answers> in place of the answers
// of the same questions. It does not change <list>.
func withAnswers(list, answers []core.Answer) []core.Answer {
	out := slices.Clone(list)
	for _, a := range answers {
		out = slices.DeleteFunc(out, func(o core.Answer) bool { return o.Name == a.Name })
		out = append(out, a)
	}
	return out
}

// mergeAnswers sets the answers of the change list from the answers of e and of
// the forms.
func (m *Model) mergeAnswers() {
	m.list.Answers = withAnswers(m.mine, m.asked)
	m.effs, m.effsBad = nil, false
	// An answer wins over the value of a pack.
	if eff, err := m.after().Effect(m.list.Items, m.list.Answers...); err == nil {
		m.eff = eff
	}
}

// dropSame takes each answer of mine that changes nothing in the files off the
// list. An answer that wins over the value of a pack stays, and
// so does one of a tool that an item adds, because its table can start empty.
func (m *Model) dropSame() {
	same := func(a core.Answer) bool {
		return !m.effect().Added[answerTool(a)] && m.inFiles(a)
	}
	if !slices.ContainsFunc(m.mine, same) {
		return
	}
	eff, err := m.after().Effect(m.list.Items)
	if err != nil {
		return
	}
	m.mine = slices.DeleteFunc(m.mine, func(a core.Answer) bool {
		_, pack := packAnswer(eff, a.Name)
		return same(a) && !pack
	})
}

// answerTool gives the tool of the answer <a>.
func answerTool(a core.Answer) string {
	t, _, _ := strings.Cut(a.Name, ".")
	return t
}

// pruneAnswers takes the answers, the picks and the edits of the keys of each tool
// that is not selected after the change list off the list, and each pick that
// names such a tool. An
// answer of asked also leaves when no item adds its tool any more (D26).
func (m *Model) pruneAnswers() {
	gone := func(a core.Answer) bool { return !m.selected(answerTool(a)) }
	m.mine = slices.DeleteFunc(m.mine, gone)
	m.asked = slices.DeleteFunc(m.asked, func(a core.Answer) bool {
		return !m.effect().Added[answerTool(a)]
	})
	m.dropSame()
	if !slices.Equal(m.list.Answers, withAnswers(m.mine, m.asked)) {
		m.mergeAnswers()
	}
	m.list.Picks = slices.DeleteFunc(m.list.Picks, func(p core.PickAnswer) bool {
		return !m.selected(p.Tool) || p.Value != "" && !m.selected(p.Value)
	})
	m.pruneKeys()
	m.syncEdits()
}

// setPicks puts the picks <answers> of the user on the change list, in place
// of the picks of the same choices. <base> has the picks of the selection with
// no answer of the change list (core.PicksOf with no List.Picks). An answer
// that changes nothing there leaves the list: the pick that a layer sets, or an
// empty answer to a pick that is not wrong.
func (m *Model) setPicks(answers []core.PickAnswer, base []core.PickState) {
	list := withPicks(m.list.Picks, answers)
	m.list.Picks = slices.DeleteFunc(list, func(a core.PickAnswer) bool {
		for _, b := range base {
			if b.Owner == a.Tool && b.Key == a.Key {
				return b.Set && b.Tool == a.Value || a.Value == "" && !b.Wrong()
			}
		}
		return a.Value == ""
	})
	m.syncEdits()
}

// withPicks gives the picks <list> with <answers> in place of the picks of the
// same choices. It does not change <list>.
func withPicks(list, answers []core.PickAnswer) []core.PickAnswer {
	out := slices.Clone(list)
	for _, a := range answers {
		out = slices.DeleteFunc(out, func(o core.PickAnswer) bool { return o.Tool == a.Tool && o.Key == a.Key })
		out = append(out, a)
	}
	return out
}

// syncEdits sets m.edits: each selected tool that no item adds, and that has a
// pick or an edit of a key on the list, or an answer of mine that changes the
// files. A tool keeps its place.
func (m *Model) syncEdits() {
	tools := slices.Clone(m.edits)
	for _, a := range m.mine {
		tools = append(tools, answerTool(a))
	}
	for _, p := range m.list.Picks {
		tools = append(tools, p.Tool)
	}
	for _, e := range m.list.Config {
		if e.File == core.ToolValues {
			tools = append(tools, e.Path[1])
		}
	}
	m.edits = nil
	for _, t := range tools {
		if slices.Contains(m.edits, t) || !m.selected(t) || m.effect().Added[t] {
			continue
		}
		if m.answersDiffer(t) || len(m.keyEdits(t)) > 0 || slices.ContainsFunc(m.list.Picks, func(p core.PickAnswer) bool { return p.Tool == t }) {
			m.edits = append(m.edits, t)
		}
	}
}

// answersDiffer tells if an answer of <t> on the change list changes the files.
func (m *Model) answersDiffer(t string) bool {
	return slices.ContainsFunc(m.list.Answers, func(a core.Answer) bool {
		return answerTool(a) == t && !m.inFiles(a)
	})
}

// pendingOf gives the questions of the tools <tools> with no answer in the
// files, on the change list and in the values of the packs of <eff>, one list
// for each tool, in the order of the tools.
func (m *Model) pendingOf(tools []string, eff *core.Effect) [][]questions.Question {
	sel := *m.state.Sel
	sel.Tools = tools
	given := m.given()
	for _, q := range questions.Of(sel.Idx, tools) {
		if v, ok := packAnswer(eff, q.Name()); ok {
			given[q.Name()] = v
		}
	}
	return byTool(core.Pending(&sel, given, nil))
}

// byTool gives the questions <qs> in one list for each tool, in their order.
func byTool(qs []questions.Question) [][]questions.Question {
	var out [][]questions.Question
	for _, q := range qs {
		if n := len(out); n > 0 && out[n-1][0].Tool == q.Tool {
			out[n-1] = append(out[n-1], q)
			continue
		}
		out = append(out, []questions.Question{q})
	}
	return out
}

// askEach opens one form for each list of <groups>, one after the other.
// <title> gives the title of the form of a tool. Each Accept goes to
// <accept>; after the last one, <done> runs. A Cancel runs <cancel>, and
// the forms after it do not open.
func (m *Model) askEach(groups [][]questions.Question, title func(tool string, n int) string,
	accept func(m *Model, answers []core.Answer), done func(m *Model) tea.Cmd, cancel func(m *Model) tea.Cmd) tea.Cmd {
	if len(groups) == 0 {
		return done(m)
	}
	qs := groups[0]
	tool := qs[0].Tool
	f := m.newForm(title(tool, len(qs)), tool, qs, func(questions.Question) (string, bool) { return "", false })
	f.done = func(m *Model, answers []core.Answer) tea.Cmd {
		accept(m, answers)
		return m.askEach(groups[1:], title, accept, done, cancel)
	}
	f.cancel = cancel
	m.showForm(f)
	return nil
}

// askPicks opens one form for each list of <groups>, one after the other: the
// picks of one owner that Apply asks. After the last Accept, <done> takes the
// answers of each form, also the empty ones. A Cancel runs <cancel>, and the
// forms after it do not open.
func (m *Model) askPicks(groups [][]values.Pick, given []core.PickAnswer,
	done func(m *Model, given []core.PickAnswer) tea.Cmd, cancel func(m *Model) tea.Cmd) tea.Cmd {
	if len(groups) == 0 {
		return done(m, given)
	}
	picks := groups[0]
	owner := picks[0].Owner
	f := &form{title: "Apply · " + owner + " needs " + plural(len(picks), "pick"), tool: owner, cancel: cancel}
	for _, pk := range picks {
		m.addPick(f, pickField{Pick: pk}, "")
	}
	f.done = func(m *Model, _ []core.Answer) tea.Cmd {
		return m.askPicks(groups[1:], append(slices.Clone(given), f.picks()...), done, cancel)
	}
	m.showForm(f)
	return nil
}

// byOwner gives the picks <picks> in one list for each owner, in their order.
func byOwner(picks []values.Pick) [][]values.Pick {
	var out [][]values.Pick
	for _, pk := range picks {
		if n := len(out); n > 0 && out[n-1][0].Owner == pk.Owner {
			out[n-1] = append(out[n-1], pk)
			continue
		}
		out = append(out, []values.Pick{pk})
	}
	return out
}

// selectHook adds the select <items>. When the tools that they add have
// questions with no answer, a form for each such tool asks them first.
// This is also true for a tool that was only a dependency (D7).
// Cancel in a form cancels the select: no change goes on the list (D6).
func (m *Model) selectHook(items ...core.Item) tea.Cmd {
	return m.selectEdit(func() { m.addItems(items) }, m.refuse, func(*Model) {})
}

// addItems puts <items> at the end of the change list, for tryEdit and
// selectEdit.
func (m *Model) addItems(items []core.Item) {
	m.list.Items = append(slices.Clone(m.list.Items), items...)
}

// editForm opens the form of the tool under the cursor of the Tools tab with
// its current answers, its picks and its other keys (e). It does nothing on a tool
// that is not selected. A tool with { from } choices first reads its picks in the
// background. Cancel keeps the old values (D6).
func (m *Model) editForm() tea.Cmd {
	r, ok := m.curTool()
	if !ok || r.group != "" || !m.selected(r.tool) {
		return nil
	}
	t := r.tool
	if len(source.ChoicesFrom(m.manifest(t).Raw)) > 0 {
		return m.readPicks(t)
	}
	m.openEdit(t, nil)
	return nil
}

// The dialog "Reading the picks ...".

// picksMsg is the end of core.PicksOf for the form of <tool>.
type picksMsg struct {
	seq  int
	tool string
	base []core.PickState
	err  error
}

// readPicks reads the picks of the selection after the change list in the
// background, with no pick of the list, and shows the dialog
// "Reading the picks ..." with a spinner. Then picksRead opens the form of
// <tool>. esc cancels it.
func (m *Model) readPicks(tool string) tea.Cmd {
	m.readSeq++
	m.reading = true
	m.modal = &modal{
		title:   "Reading the picks ...",
		width:   56,
		body:    m.readingBody(),
		buttons: line{styled(" Cancel ", stButton)},
		keys:    "esc cancel",
		onKey: func(m *Model, k tea.KeyPressMsg) tea.Cmd {
			switch k.String() {
			case "esc", "enter":
				// The result is dropped.
				m.readSeq++
				m.reading, m.modal = false, nil
			}
			return nil
		},
	}
	seq, picksOf, sd, list := m.readSeq, m.picksOf, m.opt.Side, m.list
	list.Picks = nil
	return func() tea.Msg {
		base, err := picksOf(sd, list, core.Options{})
		return picksMsg{seq: seq, tool: tool, base: base, err: err}
	}
}

// readingBody gives the body of the dialog "Reading the picks ...", with the
// frame of the spinner of the tick.
func (m *Model) readingBody() []line {
	f := []rune(spinFrames)
	return []line{{styled(string(f[m.tick%len(f)])+" Reading the values of the selected tools", stPlain)}}
}

// picksRead takes the end of core.PicksOf: it opens the form of the tool. After
// a problem, a dialog shows it, and after a key the form opens with no pick
// (D11). A result after esc is dropped.
func (m *Model) picksRead(msg picksMsg) {
	if msg.seq != m.readSeq || !m.reading {
		return
	}
	m.reading, m.modal = false, nil
	if msg.err != nil {
		m.modal = errModal(msg.err)
		m.modal.onKey = func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			m.modal = nil
			m.openEdit(msg.tool, nil)
			return nil
		}
		return
	}
	m.openEdit(msg.tool, msg.base)
}

// addEditPicks adds the pick fields of the owner <t> to the form <f>, from the
// picks <base> of the selection with no pick of the change list: each pick that
// has 2 or more candidates or is wrong, and that the overrides file does not
// set. A field starts with the pick of now: the one of the change list, else the
// one of <base>.
func (m *Model) addEditPicks(f *form, t string, base []core.PickState) {
	for _, b := range base {
		if b.Owner != t || b.Overridden {
			continue
		}
		now := b.Pick
		for _, a := range m.list.Picks {
			if a.Tool == t && a.Key == b.Key {
				now.Tool = a.Value
			}
		}
		if len(b.Candidates) < 2 && !b.Wrong() && !now.Wrong() {
			continue
		}
		// A cleared pick that a layer sets stops the next sync, so an empty text
		// is good only for a pick that no layer sets, or that is wrong.
		m.addPick(f, pickField{Pick: now, must: b.Set && !b.Wrong()}, now.Tool)
	}
}

// openEdit opens the form of e of the tool <t>: its questions, then its picks
// from <base>, then its other keys (D27).
func (m *Model) openEdit(t string, base []core.PickState) {
	qs := questions.Of(m.state.Sel.Idx, []string{t})
	f := m.newForm("The values of "+t, t, qs, m.answerOf)
	m.addEditPicks(f, t, base)
	m.addKeys(f, t)
	start := f.picks()
	f.accept = func(m *Model) error {
		var changed []core.Answer
		for _, a := range f.answers() {
			if v, ok := m.answerOf(questionOf(qs, a.Name)); !ok || v != a.Value {
				changed = append(changed, a)
			}
		}
		// A field that did not change writes nothing (D12, D13).
		picks := slices.DeleteFunc(f.picks(), func(p core.PickAnswer) bool { return slices.Contains(start, p) })
		if len(changed)+len(picks) == 0 && !f.keysChanged() {
			return nil
		}
		err := m.tryEdit(func() {
			if len(changed) > 0 {
				m.editAnswers(changed)
			}
			if len(picks) > 0 {
				m.setPicks(picks, base)
			}
			f.setKeys(m)
		})
		if err != nil && len(changed)+len(picks) == 0 && m.takeOff(f) {
			m.say(err.Error())
			return nil
		}
		return err
	}
	f.done = func(m *Model, _ []core.Answer) tea.Cmd {
		m.refreshAll()
		return nil
	}
	f.cancel = func(*Model) tea.Cmd { return nil }
	m.showForm(f)
}

// takeOff accepts the form <f> when core refused the list before the form too, and
// the form only takes edits off the list. So the user can remove two bad edits of
// two tools one after the other. It tells if it did.
func (m *Model) takeOff(f *form) bool {
	if m.checkEdits() == nil {
		return false
	}
	old, undo := slices.Clone(m.list.Config), m.keepList()
	f.setKeys(m)
	err := m.settle(m.newProjects())
	isNew := func(e core.ConfigEdit) bool {
		return !slices.ContainsFunc(old, func(o core.ConfigEdit) bool { return reflect.DeepEqual(o, e) })
	}
	if err != nil || len(m.list.Config) >= len(old) || slices.ContainsFunc(m.list.Config, isNew) {
		undo()
		return false
	}
	return true
}

// setKeys puts the value of each changed key of the form on the change list.
func (f *form) setKeys(m *Model) {
	for i, fd := range f.fields {
		if !f.changed(i) {
			continue
		}
		v, there := any(nil), f.value(i) != ""
		if there {
			v, _ = fd.key.typ.value(f.value(i))
		}
		fd.key.set(m, v, there)
	}
}

// questionOf gives the question of <qs> with the name <name>.
func questionOf(qs []questions.Question, name string) questions.Question {
	for _, q := range qs {
		if q.Name() == name {
			return q
		}
	}
	return questions.Question{}
}

// refreshAll builds the panes of each tab again.
func (m *Model) refreshAll() {
	m.refreshDetected()
	m.refreshTools()
	m.refreshPacks()
}
