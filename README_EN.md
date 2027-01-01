# my-tools

[中文](README.md)

A collection of personal CLI and MCP tools for daily development and operations. Built to fit my own habits and make things more convenient to use.

## Project Structure

```
my-tools/
├── clitool/              # CLI tools
│   ├── markdown2pdf/     # Markdown to PDF converter
│   ├── docx2markdown/    # DOCX to Markdown converter
│   ├── ssh_config_manage/# SSH config manager
│   ├── viewcsv_xlsx/     # CSV / XLSX viewer
│   ├── opencode_config/  # opencode config manager TUI
│   ├── shell_rc_manage/  # shell alias / env / function TUI
│   ├── ansible_inventory/# Ansible inventory manager TUI
│   ├── hosts_manage/     # hosts group manager TUI
│   └── mtls_proxy/       # mTLS proxy / certificate checker
└── mcptool/              # MCP tools
    ├── cmd/sshtool/      # SSH MCP Server
    └── cmd/notifytool/   # WeCom / DingTalk group robot message MCP Server
```

## Tools

### markdown2pdf

Convert Markdown files to PDF using Chrome Headless rendering. Ideal for quick document generation and note archiving.

```bash
# Usage
markdown2pdf -i input.md -o output.pdf

# Or simply
markdown2pdf input.md
```

### docx2markdown

Convert Word documents (.docx) to Markdown. Supports headings, ordered / unordered lists, tables, bold / italic / strikethrough, and hyperlinks. Embedded images are exported to files and referenced with relative paths, while TOCs and page breaks are skipped.

```bash
# Usage (output defaults to the input's name with a .md extension, next to the input file)
docx2markdown -i input.docx -o output.md

# Or simply
docx2markdown input.docx

# Skip image extraction
docx2markdown input.docx --no-images

# Custom image directory (relative to the output file's directory, default: images)
docx2markdown -images-dir assets input.docx
```

**Flags:**

| Flag | Description |
|------|-------------|
| `-i` | Input .docx file; can also be passed as a positional argument |
| `-o` | Output .md file; defaults to the input's name (`.md` extension) next to the input file |
| `-images-dir` | Directory to save extracted images, relative to the output file's directory, default `images` |
| `-no-images` | Skip image extraction, keep the image name as alt text |

### ssh_config_manage

TUI tool for managing SSH config files, built with Bubble Tea. Convenient for viewing, editing, and managing SSH connections to multiple servers. Supports cloning a host, adding many hosts at once, and moving hosts between groups.

```bash
# Usage
sshman -file ~/.ssh/config
```

**Keys:**

| Key | Action |
|-----|--------|
| `a` | Add one host |
| `t` | Create a host from a template |
| `n` | Create a template |
| `A` | Bulk add (shared User/Port/key + one host per line) |
| `c` | Clone the current host; alias gets a numeric suffix |
| `T` | Save the current host as a template |
| `m` | Move hosts to a group (select hosts → pick a group; multi-select and new groups supported) |
| `enter` / `e` | Edit the selected item (host or template) |
| `space` / `z` | Collapse/expand the current group |
| `d` | Delete (press twice, or `y` to confirm) |
| `s` | Save to file |
| `q` | Quit |

Bulk line format: `alias [hostname [user [port]]]`. A single field is used as both alias and HostName. Shared options apply to every host; per-line User/Port override them.

Host groups: annotate hosts in the ssh config with `# group: name` comments (Chinese `# 分组：名称` also works). A marker applies to all following hosts until the next group marker, and the Group field in the form can set or change it. The main list shows `▾ group (count)` rows; press `space` or `z` to collapse/expand (`enter` also works when the cursor is on a group row). Hosts without a group fall under 未分组 (ungrouped). When no host has a group, the list stays flat as before. Saving keeps host order and only writes `# group:` markers where the group changes, so ssh match precedence is unaffected.

Moving existing hosts into a group: press `m` on a host row to open the selection screen (the current host is preselected; `space` toggles, `a` selects all or clears). Pressing `m` on a group row preselects that whole group. Then press `enter` and pick the target group (an existing group, `＋ 新建分组…`, or 未分组 to remove from any group). The change stays in memory until you save with `s`. After moving, the cursor rests on the last moved host.

Templates contain User, Port, and IdentityFile, and live in special comment lines inside the ssh config file (`# sshman-template: <name>\t<User>\t<Port>\t<IdentityFile>`) so ssh ignores them. The main list marks templates with `◆` and hosts with `●`, and templates are viewable/editable directly under the `── 模板 ──` group. `n` creates a template, `T` saves the current host as a template, and `t` creates a host from a template: pick a template, then just fill in HostName (IP or hostname); a blank alias falls back to HostName.

In forms, `tab` moves fields, `ctrl+s` applies to memory, `esc` cancels. Disk write happens only on save. When the 分组 (group) field is focused, `←` / `→` cycle through existing groups (未分组 last); typing a new name creates that group. When the `ProxyJump` field is focused, `←` / `→` pick a jump host from the existing host list (the host being edited is excluded); any value can still be typed manually, and saving rejects a host using itself as its jump host. The 仅用指定密钥 (IdentitiesOnly) field cycles 未设置 (unset) / yes / no with `←` / `→`, controlling whether only the key from IdentityFile is tried. Bulk add (`A`) shared options support ProxyJump picking and the IdentitiesOnly toggle as well.

### viewcsv_xlsx

CSV / XLSX file viewer that displays content in table format with custom delimiter support, Chinese character alignment, and multi-sheet Excel files. Multiple files open fullscreen; `tab` / `shift+tab` switch files. A single file or piped (non-TTY) output still prints the table; add `--tui` to open a single file fullscreen and use search. In fullscreen, press `/` to filter the current sheet by keyword in real time, with matches highlighted.

```bash
# Usage (format auto-detected by extension)
viewcsv_xlsx input.csv
viewcsv_xlsx input.xlsx

# Read all CSV files in the current directory
viewcsv_xlsx *.csv

# Fullscreen even for a single file (enables search)
viewcsv_xlsx --tui input.csv

# Custom delimiter
viewcsv_xlsx -d "	" input.tsv

# Select a sheet (name or 1-based index, defaults to all)
viewcsv_xlsx --sheet 2 input.xlsx
viewcsv_xlsx --sheet Users input.xlsx

# No header mode
viewcsv_xlsx --no-header input.csv
```

**Keys (fullscreen, multiple files):**

| Key | Action |
|-----|--------|
| `tab` / `shift+tab` | Switch file |
| `[` / `]` | Switch sheet |
| `↑` `↓` `←` `→` / `j` `k` | Scroll |
| `/` | Search current sheet (any cell, case-insensitive) |
| `enter` | Confirm filter |
| `esc` | Cancel / clear search |
| `q` | Quit |

### shellman

TUI for managing shell aliases, environment variables, and custom functions, built with Bubble Tea. Reads/writes `.{shell}_{alias,env,functions}` in the home directory, grouped by category comments on save. Does not modify `~/.zshrc` / `~/.bashrc`; source those files yourself.

**File layout:**

| File | Content |
|------|---------|
| `~/.zsh_alias` / `~/.bash_alias` | `alias name='cmd'` |
| `~/.zsh_env` / `~/.bash_env` | `export` / assignment / snippet / path |
| `~/.zsh_functions` / `~/.bash_functions` | `name() { ... }` |

Items in the same category are written together:

```sh
# ===== Docker =====
alias dim='docker images'
alias dps='docker ps'
```

Env entries support `export KEY=value`, `KEY=value`, multi-line snippets (nvm/bun loaders, etc.), and per-category PATH fragments. PATH entries are stored as `# path:` comments and assembled at the end of the file:

```sh
# ===== Go =====
# path: $HOME/go/bin

# ===== local =====
# path: $HOME/.local/bin

export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"
```

Existing `export PATH=$PATH:...` lines are split into path entries on load; a full override such as `export PATH=/usr/bin:...` stays a normal export.

export / assign can keep alternate values; in the list, `tab` / `shift+tab` / space cycles the active value (with no alternates, `tab` still switches tabs). Alternates are stored as `# alt:` lines under the variable:

```sh
export HTTP_PROXY=http://127.0.0.1:7890
# alt: http://127.0.0.1:1087
# alt: socks5://127.0.0.1:1080
```

```bash
# Usage (defaults to current $SHELL and $HOME)
shellman

# Override shell and directory
shellman -shell bash
shellman -dir /custom
```

**Keybindings:**

| Key | Action |
|-----|--------|
| `1` / `2` / `3` | Switch Alias / Env / Functions |
| `↑` `↓` / `j` `k` | Move cursor |
| `tab` / `shift+tab` | Cycle env value when alternates exist; otherwise switch tabs |
| `space` | Cycle env value when alternates exist |
| `a` | Add |
| `enter` / `e` | Edit |
| `d` | Delete (with confirmation) |
| `s` | Save the current tab's file |
| `r` | Reload from disk |
| `o` | Switch zsh / bash |
| `?` | Help |
| `q` | Quit |

In forms: `tab` moves fields, `ctrl+s` applies, `esc` cancels. Function bodies and snippets use a textarea.

> Saving writes a `<file>.bak` backup. Existing `~/.zsh_aliases` is not read; point your rc at `source ~/.zsh_alias` if you want to migrate.

### occonfig

TUI tool for managing opencode configuration, built with Bubble Tea. Manage the global or project `opencode.json` while preserving comments, key order, and untouched fields.

**Features:**
- **Provider**: add/edit/delete custom providers (`id` / `name` / `protocol` / `npm` / `options.baseURL` / `options.apiKey`). Pick protocol `openai` or `anthropic` to fill npm package `@ai-sdk/openai-compatible` or `@ai-sdk/anthropic` (`npm` stays editable and keeps existing custom values). After `baseURL` and `apiKey` are set, press `f` (or the form button) to fetch `/models` for the selected protocol into `provider.models`; existing models only fill empty names and keep variants. New providers with no models auto-fetch on `ctrl+s`. `apiKey` accepts `{env:VAR}`. Press `v` to manage `models.variants` (`disabled` plus per-line `KEY=value` options). Keys not exposed in the form (e.g. `blacklist`) are preserved as-is.
- **MCP**: manage both `local` and `remote` servers. For local, `command` is one argv per line (e.g. `sshtool`) with a file picker, plus `environment` and `cwd`. Remote uses `url`, `headers`, `oauth`. Shared `timeout` and `enabled`; press space to toggle from the list.
- **Skills**: browse global `~/.config/opencode/skills/*/SKILL.md`, validating frontmatter (`name` / `description`). Press `a` to download a zip from a URI and extract it under a chosen directory name; press `d` to delete a skill directory.
- **Config source**: defaults to the global config; press `o` to switch to a project `opencode.json` found by walking up from the current directory.

```bash
# Usage (defaults to ~/.config/opencode/opencode.json)
occonfig

# Custom config and skills directory
occonfig -config /path/to/opencode.json -skills-dir ~/.config/opencode/skills
```

**Keybindings:**

| Key | Action |
|-----|--------|
| `1` / `2` / `3` | Switch Provider / MCP / Skills tabs |
| `↑` `↓` / `j` `k` | Move cursor |
| `a` | Add (install from zip URI on Skills tab) |
| `enter` / `e` | Edit (view full text on Skills tab) |
| `f` | Fetch models from the current Provider API |
| `v` | Manage variants for the current Provider |
| `d` | Delete (with confirmation) |
| `space` | Enable / disable MCP; disable / enable a variant in the variants list |
| `s` | Save to file |
| `r` | Reload from file |
| `o` | Switch global / project config source |
| `?` | Help |
| `q` | Quit |

**MCP local command:** in the form, Tab to the "浏览可执行文件" button and press `Enter` (or press `ctrl+f`) to open a file picker; the selected executable path is auto-filled and existing argument lines are kept.

> Saving writes a `<config>.bak` backup and normalizes the file to tab-indented JSONC (opencode-compatible).

### ansiman

TUI for Ansible inventories, built with Bubble Tea. Manage a default inventory and project inventories (INI / YAML): hosts, groups, and group vars.

**Config dir `~/.config/ansiman/`:**

| File | Content |
|------|---------|
| `config` | `default_inventory=/path/to/hosts` |
| `projects` | one `name=path` per line, separate from config |

If unset, the default path falls back to `ANSIBLE_INVENTORY` / ansible.cfg / `/etc/ansible/hosts`. Press `o` for the source page: left pane edits the default path, right pane manages the project list.

```bash
# Usage (default inventory)
ansiman

# Explicit inventory file
ansiman -file ./inventory.yml
```

**Keybindings:**

| Key | Action |
|-----|--------|
| `1` / `2` / `3` | Switch Hosts / Groups / Vars |
| `↑` `↓` / `j` `k` | Move cursor |
| `a` | Add |
| `enter` / `e` | Edit |
| `d` | Delete (with confirmation) |
| `s` | Save to file |
| `r` | Reload from disk |
| `o` | Source: default path / project list |
| `?` | Help |
| `q` | Quit |

In forms: `tab` moves fields, `ctrl+s` applies, `esc` cancels. Extra host vars and child groups use a textarea, one item per line.

> Saving writes a `<inventory>.bak` backup and keeps the original format (INI or YAML). Deleting a group moves its hosts to `ungrouped`. Rename by deleting and adding.

### hosts_manage

TUI for managing the local hosts file, built with Bubble Tea. Entries are organized in groups; only enabled groups are written to the system hosts file.

**Files:**

| File | Content |
|------|---------|
| `~/.config/hosts_manage/hosts.json` | groups and entries config (`-config` to override) |
| `/etc/hosts` | system hosts file (`-hosts` to override) |

Only a managed block inside `/etc/hosts` is maintained; content outside it is preserved verbatim:

```text
# >>> hosts_manage >>>
# ===== local =====
127.0.0.1 foo.local  # comment
# <<< hosts_manage <<<
```

```bash
# Usage (defaults: ~/.config/hosts_manage/hosts.json and /etc/hosts)
hosts_manage

# Custom config and hosts file
hosts_manage -config ./hosts.json -hosts ./hosts
```

**Keybindings:**

| Key | Action |
|-----|--------|
| `1` / `2` | Switch Groups / Entries |
| `tab` / `shift+tab` | Switch tabs |
| `↑` `↓` / `j` `k` | Move cursor |
| `g` / `home`, `G` / `end` | Jump to first / last |
| `space` | Groups tab: enable / disable the current group |
| `a` | Add group / entry |
| `enter` / `e` | Edit group / entry |
| `d` / `delete` | Delete (with confirmation; deleting a group removes its entries) |
| `s` | Save config and update hosts |
| `r` | Reload from disk |
| `?` | Help |
| `q` | Quit |

In forms: `tab` moves fields, `ctrl+s` applies, `esc` cancels. An entry is IP + hostnames (space-separated) + optional comment; the group name is read-only when editing (rename by delete and add).

> Saving writes `<config>.bak` and `<hosts>.bak` backups before updating both files. Disabled groups are not written to hosts; writing `/etc/hosts` requires appropriate permissions (use `-hosts` for a writable file when testing).

### mtlsproxy

CLI to verify mTLS certificates. Probe a target once, or listen in the clear as a reverse proxy: the browser does not need a p12; the tool presents the client cert to the mTLS server.

```bash
# terminal console: add multiple forwards and edit, start, stop, or delete each one
mtlsproxy -tui

# web console: add multiple forwards and edit, start, stop, or delete each one
mtlsproxy -ui 127.0.0.1:9000

# one-shot probe
mtlsproxy -target https://api.example.com:8443 -cert client.crt -key client.key -ca ca.crt

# HTTP reverse proxy: open http://127.0.0.1:8000 in a browser
mtlsproxy -listen 127.0.0.1:8000 -target https://api.example.com:8443 -cert client.crt -key client.key -ca ca.crt

# TCP tunnel (gRPC / raw TCP): client connects in the clear
mtlsproxy -tcp -listen 127.0.0.1:8000 -target host:50051 -alpn h2 -cert client.crt -key client.key -ca ca.crt

# local cert only (expiry, key match, optional CA)
mtlsproxy -inspect -cert client.crt -key client.key -ca ca.crt
```

**Flags:**

| Flag | Description |
|------|-------------|
| `-tui` | Start the terminal console; add forwards, edit with enter/e, toggle with space, delete with d |
| `-ui` | Start the web console, e.g. `127.0.0.1:9000`; add multiple forwards and edit, start, stop, or delete each one |
| `-target` | Target, e.g. `https://host:8443` |
| `-cert` / `-key` | Client cert and key; omit `-key` if both are in `-cert` |
| `-ca` | CA used to verify the server |
| `-listen` | Listen address; port-only binds `127.0.0.1` |
| `-tcp` | Raw TCP tunnel for gRPC / non-HTTP |
| `-alpn` | TLS ALPN, comma-separated; gRPC uses `h2` |
| `-inspect` | Check local cert only, no network |
| `-method` | After handshake, send HTTP (e.g. `GET`) |
| `-path` | HTTP path, default `/` |
| `-sni` | Override TLS ServerName |
| `-insecure` | Skip server cert verify |
| `-timeout` | Timeout, default 10s |
| `-json` | JSON output |

`-listen` defaults to an HTTP reverse proxy (pages and APIs). `/__mtls/check` only probes the handshake (502 on failure); `/__mtls/health` returns `ok`. `-tcp` is a cleartext TCP tunnel; for gRPC add `-alpn h2` and connect to `127.0.0.1:8000` with insecure/h2c. Exit code 1 on failure.

`-ui` serves a single embedded HTML page with no external assets. Certs can be uploaded as PEM files (kept in memory only) or given as server-side paths. The console runs multiple forwards in parallel, each edited, started, stopped, and deleted independently; editing a running forward stops it first and you can start it again after saving. Configs live in memory only and are cleared when the process exits. Binding the console to `127.0.0.1` is recommended.

`-tui` is the terminal version with the same capabilities, except certs must be picked from files on the server (no PEM upload). In the list, enter/e edits, space starts or stops, and d deletes; editing a running forward stops it first. Forwards also live in memory only and are cleared on exit.

| Key | Action |
|-----|--------|
| `↑` `k` / `↓` `j` | Move cursor |
| `g` / `home`, `G` / `end` | Jump to first / last |
| `a` | Add a forward (opens form) |
| `enter` / `e` | Edit the selected forward |
| `space` | Start or stop the selected forward |
| `d` / `delete` | Delete the selected forward (stops it first), with confirmation |
| `r` | Refresh status |
| `?` | Toggle help |
| `q` / `ctrl+c` | Quit; asks first when forwards are running |

In the form, `tab` / `shift+tab` move between fields, `←→` / space toggle choices and checkboxes, `ctrl+o` picks a file for the focused cert/key/CA field (or use the buttons at the bottom), `ctrl+s` adds the config, and `esc` cancels.

TUI run logs go to `mtlsproxy/mtlsproxy.log` in the system cache directory (`~/Library/Caches/mtlsproxy/` on macOS, `~/.cache/mtlsproxy/` on Linux) instead of the terminal, so they never scramble the screen; the file is cleared on the next start once it exceeds 5MB.

### notifytool (MCP Server)

WeCom / DingTalk group robot message MCP Server. Runs over stdio. Robot keys are provided as command-line flags at startup; the message text is passed to the MCP tools. The mention list can be configured as a startup default and/or passed per call — both are merged and deduplicated.

```bash
notifytool -wecom-key <wecom robot key> -dingtalk-key <dingtalk access_token> -dingtalk-secret <dingtalk sign secret> \
  -dingtalk-at-user-ids <default userids to mention>
```

You may configure only one key. `-wecom-key` / `-dingtalk-key` also accept a full webhook URL. `-timeout` sets the HTTP timeout (default 10s).

| Flag | Description |
|------|-------------|
| `-wecom-key` | WeCom robot key or full webhook URL |
| `-dingtalk-key` | DingTalk access_token or full webhook URL |
| `-dingtalk-secret` | DingTalk sign secret; omit when signing is disabled |
| `-wecom-mentioned-list` | Default WeCom userids, comma-separated; `@all` mentions everyone |
| `-wecom-mentioned-mobile-list` | Default WeCom mobile numbers, comma-separated; `@all` mentions everyone |
| `-dingtalk-at-user-ids` | Default DingTalk userids, comma-separated |
| `-dingtalk-at-mobiles` | Default DingTalk mobile numbers, comma-separated |
| `-dingtalk-at-all` | Mention everyone in DingTalk messages by default |
| `-sound` | Play a local notification sound after a successful send by default; the `sound` tool parameter overrides it |
| `-sound-file` | Default sound file; macOS defaults to `/System/Library/Sounds/Glass.aiff`, Linux uses the system sound |
| `-timeout` | HTTP timeout (default `10s`) |

Startup defaults are merged with the lists passed per call; duplicates are kept once, with startup entries first.

Sound is off by default: pass `sound: true` per call to play it, and `sound_file` to use your own audio. To make every notification audible, start the server with `-sound` (optionally `-sound-file`). Playback is asynchronous; failures are logged to stderr and never fail the send. Supported platforms: macOS via `afplay`, Linux via `ffplay` or `paplay`; other platforms skip silently.

If the DingTalk robot has "sign" enabled, `-dingtalk-secret` (the `SEC...` value under security settings) is required; the tool computes `timestamp` and `sign` automatically. You can also put `access_token` and `secret` in a full webhook URL; the tool splits them and removes `secret` from the URL. Robots without signing enabled do not need it.

**Available Tools:**
- `send_wecom_message` - Send text to a WeCom group robot
- `send_dingtalk_message` - Send text to a DingTalk group robot

**send_wecom_message parameters:**
| Parameter | Required | Description |
|-----------|----------|-------------|
| content | Yes | Text content |
| mentioned_list | No | WeCom userids, comma-separated; use `@all` to mention everyone |
| mentioned_mobile_list | No | Mobile numbers, comma-separated; use `@all` to mention everyone |
| sound | No | Play a local notification sound; defaults to the `-sound` startup flag |
| sound_file | No | Sound file path; falls back to `-sound-file` or the system default |

**send_dingtalk_message parameters:**
| Parameter | Required | Description |
|-----------|----------|-------------|
| content | Yes | Text content |
| at_mobiles | No | Mobile numbers, comma-separated |
| at_user_ids | No | DingTalk userids, comma-separated |
| is_at_all | No | Mention everyone (default false) |
| sound | No | Play a local notification sound; defaults to the `-sound` startup flag |
| sound_file | No | Sound file path; falls back to `-sound-file` or the system default |

DingTalk text messages only display mentions when the content contains `@mobile` / `@userid`; the tool appends any missing mentions to the end of the text. Success returns `{"platform":"wecom","errcode":0,"errmsg":"ok"}`; failures return an error message.

### sshtool (MCP Server)

SSH remote command execution / file transfer MCP Server. Pass an SSH config Host alias as `hostname`; `HostName` / `User` / `Port` / `IdentityFile` are read from the config. Built-in high-risk command blocking. Commands run over an SSH session; uploads and downloads use SFTP. Can be integrated into AI assistants or automation tools via MCP.

Reads `~/.ssh/config` by default, or pass `-config`. `Include` is supported.

**Built-in high-risk command blocking (applies to `runsshcommand_via_ssh` only):**

A command is rejected when its first word matches the list below — 62 commands in total (path prefixes are stripped, so `/bin/rm` counts as `rm`; matching is case-insensitive):

| Category | Commands |
|----------|----------|
| File deletion | `rm` `rmdir` `unlink` `shred` `truncate` |
| Disk / formatting | `dd` `mkfs` `mke2fs` `mkfs.ext4` `mkfs.xfs` `mkfs.btrfs` |
| Shutdown / reboot | `shutdown` `reboot` `halt` `poweroff` `init` |
| Process management | `kill` `killall` `pkill` `pkillall` |
| Privilege / sudoers | `sudo` `su` `doas` `visudo` |
| Users / groups | `passwd` `chpasswd` `useradd` `usermod` `userdel` `groupadd` `groupmod` `groupdel` |
| Permissions / attributes | `chmod` `chown` `chattr` `setfacl` |
| Mount / swap | `mount` `umount` `swapon` `swapoff` |
| Firewall / network tools | `iptables` `nftables` `ufw` `firewall-cmd` `nc` `ncat` `socat` |
| Scheduled tasks | `crontab` `at` |
| Service management | `systemctl` `service` |
| Download / file transfer | `wget` `curl` `ftp` `scp` `rsync` |
| Shell builtins | `eval` `exec` `source` |
| Background / sessions | `nohup` `screen` `tmux` |

In addition, shell substitution syntax anywhere in the command — `` ` ``, `$(`, `${` — is also rejected. Blocked calls return an error explaining why, e.g. `command "rm" is blocked for security reasons`, `command contains dangerous shell "$("`.

```bash
sshtool
# or
sshtool -config ~/.ssh/config
```

`~/.ssh/config` example:

```
Host web
    HostName 10.0.0.1
    User deploy
    Port 2222
    IdentityFile ~/.ssh/id_ed25519
```

Then call tools with `hostname=web`.

**Operation log (optional):**

Pass `-logdir` to enable it; nothing is logged when omitted:

```bash
sshtool -logdir ~/.local/state/ssh-mcp/logs
```

Each Host alias gets its own `<alias>.log` file (unsafe characters in the alias become `_`). Entries are appended in chronological order, one record per line, fields separated by tabs:

```
2026-12-06 12:34:56 +0800	web	runsshcommand	deploy@10.0.0.1:2222	cmd=uptime	exit=0
2026-12-06 12:35:10 +0800	web	uploadfile	deploy@10.0.0.1:2222	local=/tmp/src	remote=/srv/src	bytes=2048	files=3
2026-12-06 12:35:40 +0800	web	downloadfile	deploy@10.0.0.1:2222	local=/tmp/dst	remote=/srv/dst	error=remote file not found
```

- Columns: time, Host alias, action, target (`user@host:port`), then extra details
- Commands record `cmd` and `exit`; blocked or failed calls include `error`
- Transfers record `local` and `remote` (the actual destination on success), plus `bytes` / `files` / `skipped`
- Tabs and newlines inside commands are escaped as `\t` / `\n`, so one record stays on one line
- The log directory is created with mode `0700`; log files use `0600`

**Available Tools:**
- `runsshcommand_via_ssh` - Execute commands on remote hosts
- `uploadfile_via_ssh` - Upload a local file or directory over SFTP (directories are recursive)
- `downloadfile_via_ssh` - Download a remote file or directory over SFTP (directories are recursive)

**Shared parameters:**
| Parameter | Required | Description |
|-----------|----------|-------------|
| hostname | Yes | SSH config Host alias, or a real hostname / IP if not listed |
| user | No | SSH username (overrides config User) |
| port | No | SSH port (overrides config Port, default 22) |
| password | No | SSH password (optional; IdentityFile or `~/.ssh/id_*` is used otherwise) |
| key_path | No | Path to SSH private key (overrides config IdentityFile) |
| timeout | No | Connection timeout in seconds (overrides config ConnectTimeout, default 30) |

**runsshcommand_via_ssh extra parameters:**
| Parameter | Required | Description |
|-----------|----------|-------------|
| command | Yes | Command to execute |

**uploadfile_via_ssh / downloadfile_via_ssh extra parameters:**
| Parameter | Required | Description |
|-----------|----------|-------------|
| local_path | Yes | Local file or directory path |
| remote_path | Yes | Remote file or directory path. On upload, if the destination is a directory (exists or ends with `/`), the local file/directory name is appended |
| overwrite | No | Overwrite an existing destination (default: false) |
| create_dirs | No | Create missing parent directories for single-file transfers (default: false) |

Directories are transferred recursively with missing directories created and permissions preserved. Symlinks and other special files are skipped; the result reports `skipped` and `files`. Existing files are not overwritten by default (for recursive transfers, any conflict aborts before copying).

## Build

```bash
# Build all tools
make

# Build for Linux
make linux

# All TUI tools in Chinese (the default language; same as make)
make build-zhcn

# All TUI tools in English, output as <bin>-en (e.g. bin/clitool/sshman-en)
make build-en

# Single tool in English, e.g. make build-sshman-en / build-occonfig-en / build-mtlsproxy-en
make build-<target>-en

# Clean
make clean
```

TUI tools are bilingual with the language selected at link time: the default (`make` / `make build-zhcn`) builds the Chinese version, while `make build-en` links the English version via `-ldflags "-X main.lang=en"` (plus `-X` for internal packages). English binaries get an `-en` suffix so both language versions can coexist.

## Requirements

- Go 1.26+ (required by markdown2pdf, docx2markdown, occonfig)
- Chrome/Chromium (required by markdown2pdf)

## License

This project is licensed under the [WTFPL](LICENSE) (Do What The Fuck You Want To Public License).
