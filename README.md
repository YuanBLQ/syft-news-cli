# syft_cli

Go implementation of the `syft` command-line client.

## Layout

- `main.go`: CLI entrypoint
- `cmd/`: Cobra commands
- `internal/auth/`: local auth storage
- `internal/client/`: HTTP client for Syft CLI APIs
- `version.txt`: single source of truth for the CLI version
- `npm/`: npm packaging wrapper for `@orionarm/syft-cli`

## Development

Build the current platform binary:

```bash
cd cli/syft_cli
make build
./build/syft version
```

If a newer CLI version is available, `syft` may print a notice to `stderr`:

```text
New syft version available: 0.0.6 (current: 0.0.5). Run: syft upgrade
```

Upgrade the npm-installed CLI:

```bash
syft upgrade
```

Run tests:

```bash
cd cli/syft_cli
go test ./...
```

Build all release binaries:

```bash
cd cli/syft_cli
make build-all
```

The Go CLI version is injected from `version.txt` at build time.

## Codex Skill

Install the built-in Syft skill for Codex:

```bash
cd cli/syft_cli
./build/syft install-skill
```

Current support:

- Codex only

Install path:

- `$CODEX_HOME/skills/syft-cli`
- or `~/.codex/skills/syft-cli` when `CODEX_HOME` is not set

After installation, invoke the skill in Codex with:

```text
$syft-cli
```

If the installed Codex skill differs from the built-in skill bundled with the current `syft` binary, Syft may print a notice.

## Versioning

Update the release version in:

```text
cli/syft_cli/version.txt
```

Example:

```text
0.0.4
```

After that, `make build`, `make build-all`, and `make npm-stage` will all use the new version.

## npm Packaging

The npm package name is:

```text
@orionarm/syft-cli
```

After install, the command name is still:

```bash
syft
```

Prepare npm artifacts:

```bash
cd cli/syft_cli
make npm-stage
```

This does three things:

1. builds all platform binaries
2. syncs npm package versions from `version.txt`
3. stages binaries into `npm/packages/*/bin/`

Local launcher check:

```bash
node npm/bin/syft.js version
```

Publish with Makefile:

```bash
cd cli/syft_cli
make npm-publish
```

Preview publish commands without uploading:

```bash
cd cli/syft_cli
make npm-publish-dry-run
```

Create local npm tarballs for inspection:

```bash
cd cli/syft_cli
make npm-pack
```

Tarballs will be written to:

```text
cli/syft_cli/npm/dist/
```

## Release

1. Update `version.txt`
2. Run:

```bash
cd cli/syft_cli
make npm-stage
go test ./...
```

3. Publish:

```bash
make npm-publish
```

4. Verify:

```bash
npm install -g @orionarm/syft-cli
syft version
```
