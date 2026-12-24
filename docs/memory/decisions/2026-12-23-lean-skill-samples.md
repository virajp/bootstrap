DECISION 2026-12-24 ★4 | repo:bootstrap, plugin:stackgen | the user accepted the
three sample skills effect, flutter and cloudflare with d1 (D12 of
2026-12-23-skill-tools-samples); plan 3 follows their form | alt rejected: none

# The sample skills are accepted

Accepted: yes

The user examined the rendered skills `effect` (tool `node`), `flutter` and
`cloudflare` with `references/d1.md` on 2026-12-24, after the landing of
`docs/plans/2026-12-23-skill-tools-samples`, and accepted them with no change.

## The remarks that plan 3 follows

1. **The form of a skill.** A `SKILL.md`, a `references/conventions.md`, a
   `references/<service>.md` for each selected service, and the seed
   `references/local.md` for the own rules of the repository. Use the three
   samples as the model.
2. **Only customisation stays.** Each fact that documentation gives points to
   Context7 or to the documentation site (ruling 3 of
   `2026-12-23-bootstrap-owns-stack-knowledge.md`).
3. **No names of a repository.** A skill names no flavor, project, environment
   or other value of one repository; the repository writes them in
   `references/local.md` (the answer to Q1 of the flutter skill).
4. **No secret data in logs and errors.** A skill that tells an agent to log
   state, keep error data or add span attributes also says that no secret,
   token or personal data goes there (the answer to Q3 of the effect skill).
5. **Generated code is committed.** The flutter skill tells the repository to
   commit `*.g.dart` and `*.mocks.dart` (the answer to Q2).
6. **A tool that holds a deploy credential gets the release wait.** No
   `minimum_release_age = "0h"` exception for such a tool (the answer to Q4 for
   `npm:cf`).
