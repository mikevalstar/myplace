---
title: Managed machine inventory
status: active
created: 2026-07-09
updated: 2026-12-20
tags: [inventory, provisioning, dotfiles, mise, chezmoi, omarchy]
---

# Managed machine inventory

This is the human-readable inventory of what `myplace` installs and configures on managed machines. It summarizes the declarations under `home/`; those files remain the executable source of truth. The root `mise.toml` is development tooling for this repository and is not part of the machine inventory.

For implementation details and instructions for extending the setup, see the [managed setup guide](docs/guides/managed-setup.md).

## Profiles and management layers

The available profiles are `personal-mac`, `work-mac`, `personal-linux`, and `server`. The setup is shared by default; desktop-only assets are excluded from `server`, while OS-specific installation mechanisms are selected independently. An [Omarchy](https://omarchy.org/) desktop is a `personal-linux` machine with one more, OS-variant gate (`/etc/os-release` `ID=omarchy`): the distro owns its themed desktop layer, so the entries marked *not on Omarchy* below are deliberately left to it ([ADR-0026](docs/adrs/0026-omarchy-as-os-variant.md)).

- **myplace** orchestrates bootstrap, updates, drift reporting, diagnostics, and self-update.
- **chezmoi** applies the files and scripts under `home/`.
- **mise** installs registry-backed CLI tools from `home/.chezmoitemplates/mise-config.toml`, rendered to `~/.config/mise/config.toml` (or, on Omarchy, `~/.config/mise/conf.d/myplace.toml`, leaving `config.toml` to the distro's tool launchers).
- **The provision script** installs system packages, frameworks, and tools that mise should not own.

On a new machine, `install.sh` installs the `myplace` binary into `~/.local/bin`. The bootstrap flow then installs chezmoi and mise there when missing, initializes and applies this repository, and runs `mise install`. The [bootstrap workflow](docs/workflows/bootstrap-new-machine.md) is the detailed source of truth.

## Tools installed on every machine

### Managed by mise

| Area | Tools |
|---|---|
| Search and navigation | `ripgrep`, `fd`, `fzf`, `zoxide`, `eza` |
| Data and text | `jq`, `yq`, `miller`, `sd`, `fx`, `bat`, `glow`, `tlrc` (`tldr`), `okq` |
| Media | `immich-go` |
| Shell and prompts | `starship`, `atuin`, `gum` |
| Git and change review | `gh`, `delta`, `difftastic` (`difft`), `hunk`, `jj`, `lazygit`, `git-lfs`, `actionlint` |
| Development and automation | `pnpm`, `bun`, `d2`, `ast-grep`, `hyperfine`, `scc` |
| System and terminal | `herdr`, `fastfetch` |

Linux also gets `btop` from mise. macOS gets `btop` through Homebrew when Homebrew is available. Desktop profiles also get `duckdb`; servers omit it. Omarchy omits `herdr` from mise (the distro packages it and a shipped migration removes any mise copy); the managed herdr config and plugins still apply there, with herdr's own update check turned off because pacman updates it. `okq`, `immich-go`, and `scc` are not in mise's registry and are installed from their GitHub releases through mise's `github:` backend. `fastfetch` (2.69.0) and `duckdb` (1.5.6) are temporarily pinned because mise's aqua registry doesn't match their newest release assets yet.

### Managed outside mise

The idempotent provision script at `home/.chezmoiscripts/run_onchange_provision.sh.tmpl` installs or ensures:

- `git` and `zsh`
- oh-my-zsh with `zsh-autosuggestions` and `zsh-syntax-highlighting`
- rustup with the stable Rust toolchain (the `rustup` package on pacman systems, the official installer elsewhere)
- `tokei`, built with rustup's Cargo because its current releases are source-only
- `cargo-update`, built with rustup's Cargo (crates.io-only, no prebuilt release). It provides `cargo install-update`, which keeps the Cargo-installed binaries current and backs the `cargo` source of `myplace outdated`
- fnm for Node.js version management; Node is not managed by mise
- `pay-respects`
- `httpie`, `mosh`, `pv`, GNU nano, and a current Neovim (the official static build on Linux, skipped when the distro's own Neovim is already 0.10 or newer — e.g. Omarchy's)
- platform prerequisites when needed, including `bash`, `unzip`, and a C build toolchain (`base-devel` on Arch; installs go through `omarchy pkg add` when that wrapper exists)
- the managed herdr machine-title plugin and the third-party herdr command-palette plugin

On macOS, these installs use Homebrew only when it is already present; Homebrew itself is not required or installed. On supported Apple Silicon Macs, the script also attempts to install Apple's `container` CLI.

## Desktop-only additions

These apply to the current desktop profiles: `personal-mac`, `work-mac`, and `personal-linux`. The Linux block explicitly excludes `server`; the macOS entries are OS-gated because the current Mac profiles are desktop profiles.

| Capability | macOS | Linux desktop |
|---|---|---|
| 1Password CLI | Homebrew cask | Pinned binary in `/usr/local/bin`, configured for desktop-app integration |
| Nerd Fonts | Monaspace, Symbols Only, JetBrains Mono, and Fira Code Homebrew casks | The same families under `~/.local/share/fonts/NerdFonts` |
| Clipboard integration | Provided by macOS | `wl-clipboard` |
| Container GUI | Orchard cask where supported | Not installed |
| Encrypted SSH host list | Decrypted locally with the fleet age key | Decrypted locally with the fleet age key |

Desktop machines need 1Password only to fetch a missing or empty age identity during apply. Once the key exists, normal status, diff, and apply operations decrypt locally and work offline.

## Managed configuration

| Target | What is managed |
|---|---|
| `~/.zshrc` and `~/.mvdotfiles.zsh` | oh-my-zsh plugins, PATHs, mise/fnm/rustup activation, agent-safe shell behavior, Starship, zoxide, fzf, Atuin, aliases, functions, and editor defaults. Mise takes precedence over Bun globals in `~/.bun/bin`, which zsh moves to the end of PATH. On Omarchy they also source the distro's env layer and its aliases/functions (interactive shells only) and defer `EDITOR` to it |
| `~/.gitconfig` | Per-machine identity, delta pager, modern pull/push/fetch/rebase defaults, rerere, Git LFS filters, and automatic SSH signing when a public key exists |
| `~/.config/git/allowed_signers` and `ignore` | Local SSH signature verification and global ignore rules |
| `~/.ssh/config` | Shared secure defaults, OS-specific options, and the colima VM include on macOS |
| `~/.ssh/config.d/hosts` | Age-encrypted fleet host list on desktop profiles only |
| `~/.ssh/authorized_keys` | Shared authorized public keys, plus the keys only one machine should accept (gated by hostname in the template) |
| `~/.config/nvim` | LazyVim-based Neovim configuration, keymaps, options, autocmds, and colorscheme (*not on Omarchy*, which ships its own themed LazyVim tree) |
| `~/.nanorc` | GNU nano behavior and syntax highlighting |
| `~/.config/alacritty/alacritty.toml` | Alacritty terminal configuration (*not on Omarchy*) |
| `~/.config/ghostty/config` | Ghostty terminal configuration (*not on Omarchy*) |
| `~/.config/zed/settings.json` | Zed editor settings |
| `~/.config/flashspace/settings.json` | FlashSpace settings |
| `~/.config/starship.toml` | Starship prompt (*not on Omarchy*) |
| `~/.config/atuin` | Atuin behavior and Catppuccin theme |
| `~/.config/bat/config` | bat display and theme settings (*not on Omarchy*, where `BAT_THEME=ansi` follows the terminal theme) |
| `~/.config/eza/theme.yml` | eza colors and icons |
| `~/.config/hunk/config.toml` | hunk diff-viewer theme and behavior |
| `~/.config/herdr` | Multiplexer settings, command-palette binding, and the fleet-aware terminal-title plugin |
| `~/.config/tlrc/config.toml` | `tldr` client settings |
| `~/.config/gh/config.yml` | GitHub CLI settings |
| `~/.config/mise/config.toml` | The global fleet tool declaration. On Omarchy the same declaration renders to `~/.config/mise/conf.d/myplace.toml` and `config.toml` stays the distro's |
| `~/.claude/CLAUDE.md` and `~/.codex/AGENTS.md` | Claude Code and Codex share [global instructions](home/.chezmoitemplates/agent-instructions.md) on every profile. These cover coding and TypeScript conventions, documentation, tooling and collaboration. Machines with a `~/Documents/Valstar/.obsidian` directory also get vault instructions. Settings and sessions stay machine-local. |
| `~/.claude/skills/shareit/SKILL.md` and `~/.codex/skills/shareit/SKILL.md` | Claude Code and Codex share the [ShareIt skill](home/dot_claude/skills/shareit/SKILL.md) on all profiles. It fetches the current guides with curl and follows the private tagging guide for new shares, excluding Inbox. |

Machine identity and behavior are recorded as chezmoi data during bootstrap: profile, Git name, Git email, and whether the machine normally pushes shared changes.

## Managed helper commands

The following scripts are deployed to `~/.mvscripts` and placed on `PATH`. Run `mv_scripts` on a managed machine for the live list.

| Command | Purpose |
|---|---|
| `ai_installed` | Report installed AI CLI tools |
| `backup` | Create, list, and restore timestamped file backups |
| `env-diff` | Compare dotenv keys against an example without reading values |
| `gclean` | Confirm and remove stale local Git branches |
| `killport` | Kill the process listening on a TCP port |
| `mv_scripts` | List managed helper commands |
| `mvserver-init` | Bootstrap a remote Linux server with myplace over SSH |
| `portwhat` | Identify listeners on TCP ports |
| `pubip` | Print the machine's public IP |
| `repos` | Summarize repositories under `~/projects` |
| `serve-this` | Serve the current directory locally |
| `shareplan` | Publish or update raw HTML plans on `share.valstar.dev` |
| `whichver` | Display installed toolchain versions |

## Secrets and intentional machine-local state

- Secret-bearing files are committed as age ciphertext. The current encrypted asset is the desktop SSH host list.
- The fleet age identity lives at `~/.config/chezmoi/key.txt`; it is fetched from 1Password when missing or empty and is never committed.
- `shareplan` checks `SHAREIT_KEY` first, then legacy `SHAREIT_PLAN_KEY`. The optional local key lives at `${XDG_CONFIG_HOME:-$HOME/.config}/shareplan/key`, is created with owner-only permissions by `shareplan auth`, and is never managed by chezmoi.
- Servers ignore `.ssh/config.d`, so they do not decrypt the host list or need the age key or 1Password CLI.
- Neovim's `lazy-lock.json`, herdr's plugin registry, caches, logs, histories, and application-generated state remain machine-local.
- On Omarchy, the terminal, Neovim, Starship and bat configs and `~/.config/mise/config.toml` are the distro's (see above); `chsh` to zsh and the 1Password CLI app-integration toggle are one-time manual steps ([managed-setup guide](docs/guides/managed-setup.md#omarchy-the-os-variant-gate)).
- myplace logs live under `$XDG_STATE_HOME/myplace`, not in the managed config tree.

## Present only when installed separately

Shell PATH wiring recognizes `opencode`, Google Cloud SDK, MiniMax Code, Antigravity CLI, and the Windsurf CLI, but myplace does not install them. Homebrew itself is also never installed. Node versions remain fnm-managed, and Neovim plugins are fetched by LazyVim on first use.

## Keeping this inventory current

Update this file in the same change whenever bootstrap, `home/dot_config/mise/config.toml.tmpl`, `home/.chezmoiscripts/`, profile gates, managed dotfiles, or managed helper scripts change what a machine installs, configures, or deliberately leaves local.
