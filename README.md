# sshm

Manage SSH hosts, keys, and tunnels from your terminal. Search by alias or tag,
inspect the settings OpenSSH will use, and press **Enter** to connect.

![sshm Hosts screen showing sample hosts, the selected connection, its loaded key, and tags](doc/img/app.png)

Built with Go and Bubble Tea, `sshm` uses `~/.ssh/config` as the source of
truth for hosts. It calls `ssh`, `ssh-add`, `ssh-agent`, `ssh-keygen`, and
`ssh-copy-id` and **never stores passphrases**.

## Install

### Requirements

- The release binaries support Linux and macOS 12 or later on amd64 (x86_64)
  and arm64 (aarch64/Apple Silicon).
- Bash, `curl`, and standard command-line utilities, including `sha256sum`
  on Linux or `shasum` on macOS for checksum verification.
- Internet access to GitHub and a published release with binaries and checksums.
- OpenSSH tools to use sshm's SSH features.

### Install the latest release

No Go compiler or sudo is required for the default installation:

    curl -fsSL https://raw.githubusercontent.com/ragam20/ssh-manager/main/install.sh | bash

The installer downloads the latest stable release, verifies its SHA-256
checksum, and installs the executable at `~/.local/bin/sshm`.

If `~/.local/bin` is not on your `PATH`, add this line to `~/.bashrc` for
Bash or `~/.zshrc` for Zsh. For a Bash login shell, use `~/.bash_profile`:

    export PATH="$HOME/.local/bin:$PATH"

Run that line in the current terminal as well, or open a new terminal. Then
check the installation and launch sshm:

    sshm version
    sshm doctor
    sshm

`sshm doctor` reports the local SSH environment and any setup issues.

### Update

Replace the installed binary with the latest stable release:

    sshm update

The command verifies the download before replacing the running executable
through an atomic rename.

If your version predates these built-in commands, rerun the installation
command above once the latest release includes them. Reuse your original
`PREFIX` if you installed to a custom location.

### Uninstall

Remove the installed executable after confirming its path:

    sshm uninstall

Use `sshm uninstall --yes` to skip the prompt in scripts. This command works
offline.

Uninstall preserves sshm configuration, state, backups, and all files in
`~/.ssh`, including SSH keys.

Run the built-in commands as the user who owns the executable and its
`bin` directory. For package manager installations, use the package manager
to update or uninstall.

### Custom installation prefix

Set `PREFIX` on the `bash` side of the pipeline to install the executable
under `$PREFIX/bin`:

    curl -fsSL https://raw.githubusercontent.com/ragam20/ssh-manager/main/install.sh | PREFIX="$HOME/apps/sshm" bash

For this example, add `$HOME/apps/sshm/bin` to your `PATH` instead of
`$HOME/.local/bin`. The destination must be writable by your user.
`sshm update` and `sshm uninstall` use the location of the running executable
automatically.

### Build from source

Requires Git, Go 1.22 or newer, Make, and internet access to download Go modules:

    git clone https://github.com/ragam20/ssh-manager.git
    cd ssh-manager
    make install

This builds and installs to `~/.local/bin`. Configure `PATH` as above, then run
`sshm version` and `sshm doctor`. Source builds report the version recorded in
[`internal/cli/VERSION`](internal/cli/VERSION).
To update from source, run `git pull --ff-only` followed by `make install`
inside the checkout. To remove the executable, run `make uninstall`.

To install the release binary from a local checkout, run `sh install.sh`.

### Troubleshooting

- **`sshm: command not found`:** add the selected prefix's `bin` directory to
  `PATH`. For the default prefix, try `~/.local/bin/sshm version` directly.
- **Release download fails (for example, HTTP 404):** check network access and
  whether a release exists with the binary for your platform and `SHA256SUMS`.
  If no release is available yet, build from source.
- **Checksum verification fails:** the installer exits without replacing the
  installed binary. Retry the download; if it still fails, report the release
  issue rather than bypassing verification.

## Using sshm

Run `sshm` and select a row with the arrow keys or mouse. At 80 columns or
wider, the selected item's details appear beside the list. Narrower terminals
show a preview below the list when at least 16 rows are available.

| Screen | Features |
|---|---|
| 1 Hosts | Connect with automatic key loading, inspect effective SSH settings, manage favorites and tags, and deploy or copy public keys. Host edits preserve comments and config order, with automatic backups. |
| 2 Keys | Check agent status, fingerprints, and which hosts use each key. Review weak keys and file permissions, create Ed25519 keys, copy public keys, and set the agent key timeout. |
| 3 Tunnels | Save, start, and stop local, remote, and SOCKS tunnels using ControlMaster. Check each route and its status. |
| 4 Known | Review weak, conflicting, or revoked keys in `known_hosts`. Deleting an entry creates a backup. |

On Hosts, **●** means all configured identity keys are loaded. **○** means
at least one key is unloaded, missing, or still being checked. **·** means
no identity file is configured. These indicators do not test host reachability.

**★** marks a favorite and **⚠** flags a warning. On Tunnels, **●** means
running and **○** means stopped.

### Keyboard shortcuts

| Keys | Action |
|---|---|
| `1`–`4`, `Tab`, `Shift+Tab` | Select a screen, move forward, or move back |
| `↑` `↓`, `k` `j`, `PgUp` `PgDn` | Move through a list or scroll Help and Inspect |
| `/`, `Enter`, `Esc` | Search, apply, or clear a filter. Try `#prod` on Hosts |
| `Enter`, `i` | Connect to a host or inspect its effective SSH configuration |
| `Space` | Load or unload keys on Hosts and Keys, or start or stop a tunnel |
| `f`, `t`, `s` | Toggle a favorite, edit tags, or change the sort order on Hosts |
| `a`, `e`, `D` | Add, edit, or delete a host or tunnel. On Known, `D` deletes an entry |
| `n`, `t` | Create a key or change the agent timeout on Keys |
| `?`, `q` | Show all shortcuts or quit from the main screen |

## Commands

    sshm list [-n] [--json]     list hosts
    sshm connect <host>         connect directly
    sshm tunnel list            show saved tunnel names, IDs, and status
    sshm tunnel start <name|id>
    sshm tunnel stop <name|id>
    sshm env                    eval "$(sshm env)"
    sshm doctor                 inspect the SSH environment
    sshm completion bash|zsh    print shell completion script

`SSHM_CONFIG` overrides the SSH config path (also used with `ssh -F`).

The tunnel commands use the tunnels saved in the Tunnels screen. If a name is
shared by multiple tunnels, use the ID shown by `sshm tunnel list`.

## Data owned by sshm

- `~/.config/sshm/state.json` — favorites, tags, history, tunnels, key timeouts
- `~/.local/state/sshm/backups/` — backups of config and known_hosts before changes (20 most recent)

## Code layout

    cmd/sshm/             thin entry point
    internal/cli/         non-interactive commands and completion
    internal/tui/         Bubble Tea model (model, input, actions, form, view)
    internal/sshconfig/   parser and writer for ~/.ssh/config
    internal/agent/       ssh-agent / ssh-add
    internal/keys/        key inspection, listing, and creation
    internal/knownhosts/  parser, audit, and deletion
    internal/tunnel/      tunnel definitions and control
    internal/store/       state.json
    internal/doctor/      SSH environment checks
    internal/clipboard/   copy (wl-copy/xclip/xsel/pbcopy, OSC 52 fallback)
    internal/fsutil/      atomic writes and backups
    internal/sshcmd/      ssh arguments and execution
    internal/paths/       file locations

## Release versioning

Versions use `MAJOR.MINOR.PATCH`, for example `0.1.1`. Local builds and
GitHub release binaries embed the version from `internal/cli/VERSION`.

Update `internal/cli/VERSION` and commit it before tagging the release.
To publish a commit with version `0.1.1`, create and push an annotated tag.

    git tag -a v0.1.1 -m "Release v0.1.1"
    git push origin v0.1.1

The release workflow checks the tag against `VERSION` before publishing.
