---
name: shareit
description: Publish to Mike's sharing server at share.valstar.dev — HTML plans, polls, and photo albums. Use when asked to share, publish, or post a plan, poll, or album, or when shareit or share.valstar.dev is mentioned.
---

# shareit

shareit is Mike's personal sharing server at https://share.valstar.dev.

The API contract is https://share.valstar.dev/llms.txt. Fetch it before making any request and follow it; do not work from memory, it changes with the server.

```sh
curl -fsS https://share.valstar.dev/llms.txt
```

## Share key

Every `/api/*` request needs the `X-Share-Key` header. The key is `$SHAREIT_PLAN_KEY` when set, otherwise the contents of `${XDG_CONFIG_HOME:-$HOME/.config}/shareplan/key`. Read it into a shell variable inside the command that uses it. Never print it, and never put it in a plan, a poll, or a URL.

If neither exists, ask Mike to run `shareplan auth`.

## Plans

For HTML plans, use the `shareplan` helper instead of raw curl. It handles the key and prints the public URL plus the command to update the same plan later. Run `shareplan --help` for usage.
