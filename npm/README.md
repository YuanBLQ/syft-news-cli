# Syft CLI

Official command-line client for Syft.

Website: https://syft.ai

## Install

```bash
npm install -g @orionarm/syft-cli
```

After installation, the command is:

```bash
syft
```

## Get Started

Sign in:

```bash
syft login
```

Check your current login status:

```bash
syft status
```

Upgrade to the latest npm version:

```bash
syft upgrade
```

Install the built-in Codex skill:

```bash
syft install-skill
```

Current support:

- Codex only

If the installed Codex skill no longer matches the built-in skill bundled with the current `syft` binary, Syft may print a notice.

View the topics you follow:

```bash
syft following
```

Search your news pool:

```bash
syft search "AI News"
```

Search the global Syft news pool:

```bash
syft global-search "AI News"
```

View top stories from your news pool:

```bash
syft top
```

## Help

Show command help:

```bash
syft help
```

Show the CLI version:

```bash
syft version
```

Sign out:

```bash
syft logout
```
