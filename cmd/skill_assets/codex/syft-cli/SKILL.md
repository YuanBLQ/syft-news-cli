---
name: syft-cli
description: Use this skill when the user wants to retrieve or analyze news with the local `syft` CLI, including personal news search, global news search, followed topics, top stories, and Syft login status.
---

# Syft CLI

Use the local `syft` command to retrieve and analyze news from Syft.

## When To Use

Use this skill when the user wants to:

- inspect followed topics
- search the user's personal news pool
- search the global Syft news pool
- review top stories from the user's news pool
- analyze recent news for a topic, company, or theme using Syft results
- log in or check login status
- install the built-in Syft Codex skill locally

## Workflow

1. Use the installed local `syft` CLI. Prefer the CLI over direct Syft web API calls when the task is already supported by the command.

2. Check login state first when the command requires auth:

```bash
syft status
```

3. Choose the retrieval path that matches the task:

- Use `syft following` when the user wants the topics already followed by the account.
- Use `syft top` for high-scoring recent stories in the user's news pool.
- Use `syft search` for query-based retrieval inside the user's news pool.
- Use `syft global-search` for query-based retrieval across the global Syft news pool.

4. If the user needs topic-specific top stories, get topic ids first:

```bash
syft following
```

5. Use the appropriate command:

```bash
syft login
syft search "<query>"
syft search "<query>" --limit 20 --rerank 5
syft global-search "<query>"
syft global-search "<query>" --limit 20 --rerank 5
syft top
syft top --topic-id <id>
syft upgrade
syft install-skill
```

6. When the user asks for analysis, first retrieve the relevant stories with `search`, `global-search`, or `top`, then analyze the returned items. Base the analysis on the actual titles, timestamps, scores, summaries, and refs from the JSON output.

## Best Practices

- Start with `syft status` before commands that require login or paid features. It quickly shows whether the user is signed in and which plan is active.
- If the user is exploring one of their followed topics, use `syft following` first, then `syft top --topic-id <id>`. This usually gives a cleaner topic view than a broad keyword search in the personal news pool.
- For a quick first pass, start without `--rich`. The output stays lighter and you can scan more items. Turn on `--rich` when you need summaries and source links for a smaller shortlist.
- `syft search`, `syft global-search`, and `syft top` can return duplicate or closely related stories, so use a slightly larger `--limit` when you need enough unique items for analysis.
- If the first results feel too broad, reduce `--days` to focus on fresher news. If they feel too narrow, increase `--days` to widen coverage.
- When using `--rerank`, first give the command enough candidates with `--limit`, then keep `--rerank` smaller than or equal to `--limit` for the final shortlist.
- If the user needs the global Syft news pool but does not have access yet, ask them to upgrade to a paid plan in the Syft app first, then use `syft global-search`.
- For `syft top`, continue with later `--page` values while `has_more` is `true` if you need more than the first page.
- If `syft login` runs in a terminal without a GUI browser, ask the user to open the printed login URL manually.
- If Syft reports that the CLI or bundled Codex skill is newer, use `syft upgrade` or `syft install-skill` to keep the local setup aligned.

## Notes

- Most commands return JSON.
- Read exact fields from JSON instead of paraphrasing loosely.
- `syft search`, `syft global-search`, and `syft top` return `created_at`, `publish_date`, and `publish_datetime_utc`.
- `syft search` and `syft global-search` support `--rerank <n>` for cross-encoder reranking and more accurate relevance ordering.
- `--rerank` is only supported for paid users, and `n` must not be greater than `--limit`.
- `syft top` uses `--topic-id`, not topic name.
- For topic analysis inside the user's news pool, prefer `syft following` -> `syft top --topic-id ...`.
- For query-driven analysis, prefer `syft search` or `syft global-search`.
- If the CLI returns `Unauthorized`, run `syft login`.
- If the CLI returns rate limit errors, surface them clearly.
- If the CLI indicates that a newer version is available, use `syft upgrade`.
- `syft install-skill` currently supports Codex only.
