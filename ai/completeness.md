# AI interaction disclosure

The candidate confirmed that Codex was the only AI assistant used, that no other AI autocomplete was used and that all three Section 6 answers were completed independently without AI drafting, translation or polishing. The [candidate’s confirmation](sessions/01-setup.jsonl#L120-L122) is preserved in the transcript. The planning discussion covered assessment requirements and the topics of Section 6.

## Evidence map

- [Session index](session-index.csv) covers six interactive Codex sessions from the main checkout and its linked worktree. Seven local JSONL segments were found. Two segments of the database design conversation share a session ID and are included in order in a single file. Session headers identify parent threads so inherited history can be read once.
- [Decision log](decision-log.md) connects specific decisions and corrections to messages, verification output and commits.
- [Tool timeline](tool-actions/timeline.csv) orders tool calls and outputs across overlapping sessions. Paths are relative to ai/. The line column points to the full event in the corresponding session. Match calls to results by call_id. Two ambient browser context records have no matching request.
- [Checksums](SHA256SUMS) cover the sessions, timeline, index and both Markdown files. From the repository root run `cd ai && shasum -a 256 -c SHA256SUMS`.

## Tools and scope

Codex reported model `gpt-6.3-astra`. Codex used its shell and file editing tools, PDF rendering, image generation for UI proposals, browser preview and local browser checks. Shell operations include Git, Go, SQLite, Python, Node.js, npm, Vite and Make. The image tool was invoked within the console session. No separate image model identifier is asserted. The repository's [AGENTS.md](../AGENTS.md) is an empty placeholder.

The session index uses Beijing time (UTC+08:00) and records the session creation time and last included event. It links commits by affected work, regardless of who ran Git. The initial repository commit, intervening manual changes and independent written answers are not attributed to AI. Work in a separate checkout explains the gap before database files appeared on main. See the [path check and file comparison](sessions/02-design.jsonl#L37-L48). The README was edited in a separate session while implementation continued.

## Export limitations

These are sanitized JSONL extracts of local Codex interaction records. They preserve the user messages, assistant replies and progress messages, tool arguments, commands, edits and recorded outputs, including errors, abandoned approaches and retries. The original language and existing tool truncation are retained. Source line and segment numbers identify records within the local logs.

- The export keeps interactive records. It excludes automatic runtime metadata, account information, internal platform configuration, automated permission review and an empty fork with no interactions. It does not reconstruct text that the original tools truncated.
- Personal contact details, local home paths, unrelated session listings and non-project tool manuals are marked with narrow redactions. Demo identities remain available for reproduction. Image records carry media type, byte length and SHA-256 of the recorded bytes. Embedded PDF page renders, proposed mockups and browser screenshots are omitted as binaries.
- The setup conversation was reopened for packaging. Its ended_at is a snapshot boundary, not a claim that the live chat ended then. The export cannot contain its own final write, subsequent integrity checks or the closing chat reply. All six sessions are indexed through the recorded snapshot. The packaging commit's own hash is necessarily outside this index.
