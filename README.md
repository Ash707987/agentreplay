# AgentReplay

Scrub, compare and branch coding-agent transcripts in an offline HTML timeline.

[![Build and test](https://github.com/Ash707987/agentreplay/actions/workflows/build.yml/badge.svg)](https://github.com/Ash707987/agentreplay/actions/workflows/build.yml)

## Quick start

Requires Go 1.22 or later for source installation. [Prebuilt binaries](https://github.com/Ash707987/agentreplay/releases) are produced on version tags.

```sh
go install github.com/Ash707987/agentreplay@latest
agentreplay -at 3 example.jsonl
```

Open [the example transcript](example.jsonl) and try a complete replay.

```sh
agentreplay -play 400ms example.jsonl
agentreplay -at 3 -branch prefix.jsonl example.jsonl
agentreplay -compare prefix.jsonl -html timeline.html example.jsonl
```

Open timeline.html locally. The slider advances both runs by event number. Filter by a path, tool name or error. The report is self-contained. Existing output files are protected from overwrites.

## Input

Accepts one JSON record per line. Native event types are user, assistant, tool, result, edit, error and checkpoint. Optional fields include timestamp, text, path, tool, tokens and cost_usd. Token and cost totals require explicitly reported values. Zero can mean unavailable. Repeated calls share the exact tool name and input text.

The reader also recognizes selected Codex event_msg and response_item function events and Claude Code text and tool blocks. Unsupported or malformed records are counted as skipped. Lines over 16 MiB stop the import.

## Privacy and replay

The timeline displays recorded data only. Branching copies normalized events to a new file. It does not restore a working tree or re-execute recorded commands. The HTML contains the transcript in plaintext. Treat generated reports like source code and inspect them before sharing.

## Install a release

Download the executable for your operating system and architecture together with SHA256SUMS.txt from the same release. Compare the file digest with its entry before running. Linux and macOS users can run `shasum -a 256 FILE`, then `chmod +x FILE`. On Windows, use `Get-FileHash FILE -Algorithm SHA256` in PowerShell. Rename the verified executable to `agentreplay` (keep .exe on Windows) and put it on your PATH.

## Development

Run `go test ./...` from the repository root. Open [docs/index.html](docs/index.html) locally for a visual quick start.
