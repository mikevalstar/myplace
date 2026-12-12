---
name: shareit
description: Use Mike's Shareit server at share.valstar.dev to publish or update HTML plans, reports, demos, polls, photos and albums, downloadable files, code snippets, and short links. Also use for Shareit inbox and poll results requests.
---

# Shareit

Fetch the current public API guide once before using the API. Use only endpoints documented by the live guide. If the fetch fails, stop and report the failure.

```sh
curl -fsS https://share.valstar.dev/llms.txt
```

## Choose the sharing method

- For a plan, report, or demo, prepare one self-contained HTML file with a title. Embed local assets. Use `shareplan plan.html` to create or `shareplan --update <slug-or-public-url> plan.html` to replace an existing plan in place. If the helper is unavailable, use the guide's POST or PUT example.
- For votes, use the polls API. Read the poll before editing options and preserve IDs to keep votes.
- For photos, create or select an album and upload each file separately. Originals retain metadata including GPS. A photo link exposes the surrounding album, so isolate a single photo when needed. Verify the album contents and expiry before returning a link.
- For a downloadable file (PDF, ZIP, anything served as-is), upload it to the files API, one file per request. File content can't be replaced; to revise, upload a new file and expire the old one.
- For source code or config to read in the browser, use the snippets API. Build the JSON with `jq --rawfile` so quotes, newlines, and `$` survive. A PATCH with `files` replaces the whole list.
- For a short URL, use the links API with an `http(s)` target. To repoint an existing short link, PATCH its `target`.
- Files, snippets, links, and albums take `expiresAt`. To take one down, PATCH `expiresAt` to now. Expiry is reversible and keeps the data on the server. `/inbox` is for receiving files privately.

## Before any API call or shareplan upload

`SHAREIT_KEY` should be available in the agent's environment. Check with `test -n "${SHAREIT_KEY:-}"`. If missing or empty, stop and ask the user to set and export `SHAREIT_KEY` where the agent runs. The owner can find it at https://share.valstar.dev/admin/plans. Never ask for the value in chat. On HTTP 401, ask the user to check or replace it.

Use the key only in the `X-Share-Key` header for `https://share.valstar.dev/api/` requests. Never print it, trace requests, forward it to another host, or include it in shared content or URLs.

Anyone with the link can view the share. Review the intended content for secrets or private data. After success, return the public `url` and retain the slug for revisions. Report failed or incomplete uploads explicitly.
