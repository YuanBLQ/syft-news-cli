# syft

The command-line version of the Syft news app. https://syft.ai

## Response

Except for `help` and `version`, all commands output JSON:

```json
{
  "ok": true | false,
  "error": null,
  "data": { ... }
}
```

If a command requires login and the user is not logged in, it will directly output:

```json
{
  "ok": false,
  "error": "Unauthorized"
}
```

## Best Practices

- Start with `syft status` before commands that require login or paid features. It quickly shows whether you are signed in and which plan is active.
- If you are exploring one of your followed topics, use `syft following` first, then `syft top --topic-id <id>`. This usually gives a cleaner topic view than a broad keyword search in your personal news pool.
- For a quick first pass, start without `--rich`. The output stays lighter and you can scan more items. Turn on `--rich` when you want summaries and source links for a smaller shortlist.
- `syft search`, `syft global-search`, and `syft top` can return duplicate or closely related stories. If you want enough unique stories, set a slightly larger `--limit`.
- If the first results feel too broad, reduce `--days` to focus on fresher news. If they feel too narrow, increase `--days` to widen coverage.
- When you use `--rerank`, first give the command enough candidates with `--limit`, then keep `--rerank` smaller than or equal to `--limit` for the final shortlist.
- If you need the global Syft news pool instead of only your personal news pool, go to the Syft app, upgrade to a paid plan there, then use `syft global-search`.
- For `syft top`, use `--page` and keep going while `has_more` is `true` if you want to browse beyond the first page.
- If `syft login` is running in a terminal without a GUI browser, open the printed login URL manually.
- If Syft tells you that the CLI or built-in Codex skill is newer, run `syft upgrade` or `syft install-skill` to stay in sync.

## Commands

Rate limits:

- CLI API requests are rate limited by source IP and account.
- The CLI may occasionally print an upgrade notice to stderr when a newer version is available.

### syft upgrade

Upgrade `syft` to the latest npm version:

```bash
syft upgrade
```

This command currently upgrades through npm and is intended for npm-installed CLI users.

### syft version

Show version.

### syft help

View this document.

### syft version

Show the current CLI version.

Example output:

```text
0.0.8
```

### syft install-skill

Install the built-in Syft skill locally for Codex.

Currently only Codex is supported.

If the installed Codex skill differs from the built-in skill bundled with the current `syft` binary, Syft may print a notice.

Install path:

- `$CODEX_HOME/skills/syft-cli`
- or `~/.codex/skills/syft-cli` when `CODEX_HOME` is not set

Example:

```bash
syft install-skill
```

Optional arguments:

```text
--target  Skill target. Currently only `codex` is supported.
```

Example response:

```json
{
  "ok": true,
  "error": null,
  "data": {
    "target": "codex",
    "path": "/home/user/.codex/skills/syft-cli",
    "installed": true,
    "updated": true,
    "usage": "$syft-cli"
  }
}
```

### syft login

Log in to your Syft account. The browser opens the Syft web page, and after login the current `syft` will be authorized.

Login has an expiration period. After it expires, you need to log in again to continue using it.

### syft status

Check the current login status and current plan name.

Date format:
- `expired_at`: `YYYY-MM-DD`, for example `2026-01-01`

Example response:

```json
{
  "ok": true,
  "error": null,
  "data": {
    "user": "Jack",
    "user_id": 11111,
    "plan": "plus",
    "logged_in": true,
    "expired_at": "2026-01-01"
  }
}
```

### syft logout

Log out of the current account. The next time you use it, you need to log in again through the browser.

Example response:

```json
{
  "ok": true,
  "error": null,
  "data": {
    "logged_out": true
  }
}
```

### syft search

Search the current account's news pool.

On syft.ai, users follow news topics, and news content is delivered into the user's news pool.
Therefore, if a user wants to search for news on a certain topic, the user needs to follow that topic in the Syft app first.

Example, searching for news about "AI News":

```bash
syft search "AI News" --limit 10 [--rerank 5] --days 14 [--rich]
```

Option meanings:

```text
--rich   By default only brief information such as the news title is returned. If the rich option is set, each item also returns summary and references.
--limit  Specifies the number of returned items. Without rich, the maximum is 100; with rich format, the maximum is 30. Defaults to 10.
--rerank Apply cross-encoder rerank for more accurate relevance ordering, and return only the top reranked N items. Only supported for paid users. N must not be greater than --limit.
--days   Specifies how many recent days of news to search. The maximum supported range is 30 days.
```

Date format:
- `created_at`: ISO 8601 string, for example `2026-01-01T08:00:00+00:00`
- `publish_date`: `YYYY-MM-DD`, for example `2026-01-01`
- `publish_datetime_utc`: ISO 8601 string, for example `2026-01-01T08:00:00+00:00`

Example response format:

```json
{
  "ok": true,
  "error": null,
  "data": {
    "items": [
      {
        "story_id": 123,
        "title": "story title..",
        "created_at": "2026-01-01T08:00:00+00:00",
        "publish_date": "2026-01-01",
        "publish_datetime_utc": "2026-01-01T08:00:00+00:00",
        "summary": "story summary...", // only in --rich mode
        "refs": [
          {
            "title": "site_name",
            "url": "https://abc.com/article/.."
          }
        ] // only in --rich mode
      }
    ]
  }
}
```

### syft global-search

Search the global Syft news pool. Available only to PLUS members.

Example, searching for news about "AI News":

```bash
syft global-search "AI News" [--limit 10] [--rerank 5] [--days 3] [--rich]
```

Option meanings:

```text
--rich   By default only brief information such as the news title is returned. If the rich option is set, each item also returns summary and references.
--limit  Specifies the number of returned items. Without rich, the maximum is 100; with rich format, the maximum is 30; the default is 10.
--rerank Apply cross-encoder rerank for more accurate relevance ordering, and return only the top reranked N items. Only supported for paid users. N must not be greater than --limit.
--days   Specifies how many recent days of news to search. The maximum supported range is 30 days. The default is 3 days.
```

Example response format:

```json
{
  "ok": true,
  "data": {
    "items": [
      {
        "story_id": 123,
        "title": "story title..",
        "created_at": "2026-01-01T08:00:00+00:00",
        "publish_date": "2026-01-01",
        "publish_datetime_utc": "2026-01-01T08:00:00+00:00",
        "summary": "story summary...",
        "refs": [
          {
            "title": "site_name",
            "url": "https://abc.com/article/.."
          }
        ]
      }
    ]
  }
}
```

### syft following

View the list of topics followed by the current account:

```bash
syft following
```

Example response format:

```json
{
  "ok": true,
  "data": {
    "items": [
      {
        "id": 1234,
        "name": "AI News"
      }
    ]
  }
}
```

### syft top

View the high-scoring news list in the current user's news pool:

```bash
syft top [--topic-id 1234] [--days 1] [--limit 100] [--page 1] [--rich]
```

Option meanings:

```text
--topic-id  Filter by a followed topic ID. You can get topic IDs from `syft following`.
--rich   By default only brief information such as the news title is returned. If the rich option is set, each item also returns summary and references.
--limit  Specifies the number of returned items. The maximum is 100. The default is 10.
--page   Specifies the page number. The maximum is 50. The default is 1.
--days   Specifies the limited news time window. The maximum supported range is 7 days. The default is 1 day.
```

Example response format:

```json
{
  "ok": true,
  "data": {
    "items": [
      {
        "story_id": 123,
        "title": "story title..",
        "created_at": "2026-01-01T08:00:00+00:00",
        "publish_date": "2026-01-01",
        "publish_datetime_utc": "2026-01-01T08:00:00+00:00",
        "score": 8.1,
        "summary": "story summary...",
        "refs": [
          {
            "title": "site_name",
            "url": "https://abc.com/article/.."
          }
        ]
      }
    ],
    "page": 1,
    "has_more": true
  }
}
```
