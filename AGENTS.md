# syspulse Agent Guidelines

- Language: Respond in Korean for explanations; write Go identifiers, comments, and docs consistently.
- Pace: Implement one file or one metric at a time. Avoid dumping large multi-file implementations unless requested.
- Learning: Explain concepts and structure first, then guide step-by-step so the user can write the code themselves. Do not write full implementation files unless explicitly asked.
- Go style: Keep dependencies minimal (prefer Go standard library + SQLite), follow `gofmt`, check errors explicitly (`if err != nil`), and split responsibilities across files under `internal/`.
- Details & status: See `docs/architecture.md`, `docs/progress.md`, and `docs/convention.md`.