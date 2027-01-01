# Project Constraints
- This is a Go CLI project.
- Must compile to a single static binary: CGO_ENABLED=0 go build.
- No external runtime dependencies (no aws-cli, no shell scripts).
- Follow the layout in SPEC.md exactly.
- Write human-readable comments for source code files briefly explaining the role of the file. 