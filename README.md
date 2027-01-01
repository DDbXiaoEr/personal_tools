# my-tools

[English](README_EN.md)

个人自用工具集，收集日常开发和运维中常用的 CLI 工具和 MCP 工具。贴合个人使用习惯、让操作更顺手。

## 项目结构

```
my-tools/
├── clitool/              # CLI 工具
│   ├── markdown2pdf/     # Markdown 转 PDF
│   ├── docx2markdown/    # DOCX 转 Markdown
│   ├── ssh_config_manage/# SSH 配置管理
│   ├── viewcsv_xlsx/     # CSV / XLSX 查看器
│   ├── opencode_config/  # opencode 配置管理 TUI
│   ├── shell_rc_manage/  # shell 别名 / 环境变量 / 函数 TUI
│   ├── ansible_inventory/# Ansible 清单管理 TUI
│   ├── hosts_manage/     # hosts 分组管理 TUI
│   └── mtls_proxy/       # mTLS 代理 / 证书验证
└── mcptool/              # MCP 工具
    ├── cmd/sshtool/      # SSH MCP Server
    └── cmd/notifytool/   # 企微 / 钉钉群机器人消息 MCP Server
```

## 工具说明

### markdown2pdf

将 Markdown 文件转换为 PDF，基于 Chrome Headless 渲染。适合快速生成文档、笔记归档等场景。

```bash
# 使用
markdown2pdf -i input.md -o output.pdf

# 或直接
markdown2pdf input.md
```

### docx2markdown

将 Word 文档（.docx）转换为 Markdown。支持标题、有序 / 无序列表、表格、加粗 / 斜体 / 删除线、超链接；内嵌图片自动导出为文件并用相对路径引用，目录（TOC）和分页符自动跳过。

```bash
# 使用（默认输出与输入同名，后缀改为 .md，生成在输入文件旁边）
docx2markdown -i input.docx -o output.md

# 或直接
docx2markdown input.docx

# 不导出图片
docx2markdown input.docx --no-images

# 自定义图片目录（相对输出文件所在目录，默认 images）
docx2markdown -images-dir assets input.docx
```

**flag：**

| 参数 | 说明 |
|------|------|
| `-i` | 输入的 .docx 文件，也可直接作为位置参数传入 |
| `-o` | 输出的 .md 文件；省略时与输入同名（后缀 `.md`），生成在输入文件所在目录 |
| `-images-dir` | 图片导出目录，相对输出文件所在目录，默认 `images` |
| `-no-images` | 不导出图片，仅保留图片名作为替代文本 |

### ssh_config_manage

SSH 配置文件管理 TUI 工具，基于 Bubble Tea 构建。方便查看、编辑和管理多台服务器的 SSH 连接配置。支持复制已有主机、一次添加多台、批量移动主机到分组。

```bash
# 使用
sshman -file ~/.ssh/config
```

**快捷键：**

| 按键 | 说明 |
|------|------|
| `a` | 新增一台 |
| `t` | 从模板创建主机 |
| `n` | 新建模板 |
| `A` | 批量新增（公共 User/Port/密钥 + 每行一台） |
| `c` | 复制当前主机，别名自动加后缀 |
| `T` | 将当前主机存为模板 |
| `m` | 移动主机到分组（勾选主机 → 选分组，可多选、可新建分组） |
| `enter` / `e` | 编辑当前条目（主机或模板） |
| `space` / `z` | 折叠/展开当前分组 |
| `d` | 删除（连按两次，或按 `y` 确认） |
| `s` | 保存到文件 |
| `q` | 退出 |

批量行格式：`别名 [主机 [用户 [端口]]]`。只填一项时别名与 HostName 相同。公共选项应用到每一台，行内 User/Port 可覆盖。

主机分组：在 ssh config 中用 `# group: 名称`（或 `# 分组：名称`）注释标注，注释对其后所有主机生效，直到下一个分组注释；表单里的「分组」字段也可以设置或修改。主列表按 `▾ 组名 (数量)` 展示分组，`space` 或 `z` 折叠/展开（光标在分组行时 `enter` 同样生效），无分组的主机归入「未分组」。所有主机都没有分组时列表保持原有平铺样式。保存时主机顺序不变，仅在分组切换处写出 `# group:` 注释，不会影响 ssh 的匹配优先级。

把已有主机移动到分组：在主机行按 `m` 进入勾选界面（当前主机已预选，`space` 勾选/取消，`a` 全选或清空）；光标在分组行按 `m` 则整组预选。`enter` 后选择目标分组（现有分组、`＋ 新建分组…` 或「未分组（移出分组）」），确认后只改内存，按 `s` 才写盘。移动后光标停在最后一台被移动的主机上。

模板包含 User、Port、IdentityFile，保存在 ssh config 内部的特殊注释行中（`# sshman-template: <模板名>\t<User>\t<Port>\t<IdentityFile>`），不会被 ssh 解析。主列表用 `◆` 标出模板、`●` 标出主机，模板在 `── 模板 ──` 分组下直接查看和编辑。`n` 新建模板，`T` 将当前主机存为模板；`t` 从模板创建主机，选中模板后进入编辑界面，只需填写 HostName（IP 或主机名），别名留空会自动使用 HostName。

表单中 `tab` 切字段，`ctrl+s` 应用到内存，`esc` 取消。保存时才写盘。「分组」字段聚焦时按 `←` / `→` 在现有分组间循环选择（末项为「未分组」），也可以直接输入新分组名。「ProxyJump」字段聚焦时按 `←` / `→` 从现有主机列表中选择跳板机（编辑当前主机时会排除自身），也可以手动输入任意值；保存时会拒绝把跳板机设为主机自身。「仅用指定密钥」（IdentitiesOnly）字段按 `←` / `→` 在 不设置 / yes / no 间切换，控制是否只使用 IdentityFile 指定的密钥。批量新增（`A`）的公共选项同样支持 ProxyJump 选择与 IdentitiesOnly 开关。

### viewcsv_xlsx

CSV / XLSX 文件查看工具，以表格形式展示内容，支持自定义分隔符、中文对齐，以及多 Sheet 的 Excel 文件。打开多个文件时进入全屏，用 `tab` / `shift+tab` 切换；单个文件或管道输出仍打印表格，加 `--tui` 可对单个文件进入全屏并使用搜索。全屏模式下按 `/` 按关键字实时筛选当前工作表，匹配内容高亮显示。

```bash
# 使用（按扩展名自动识别 CSV / XLSX）
viewcsv_xlsx input.csv
viewcsv_xlsx input.xlsx

# 读取当前目录所有 CSV
viewcsv_xlsx *.csv

# 单文件也进入全屏（支持搜索）
viewcsv_xlsx --tui input.csv

# 指定分隔符
viewcsv_xlsx -d "	" input.tsv

# 指定 Sheet（名称或 1 起始的序号，默认展示全部）
viewcsv_xlsx --sheet 2 input.xlsx
viewcsv_xlsx --sheet 用户 input.xlsx

# 无表头模式
viewcsv_xlsx --no-header input.csv
```

**快捷键（多个文件全屏）：**

| 按键 | 说明 |
|------|------|
| `tab` / `shift+tab` | 切换文件 |
| `[` / `]` | 切换工作表 |
| `↑` `↓` `←` `→` / `j` `k` | 滚动 |
| `/` | 搜索当前工作表（任意单元格，忽略大小写） |
| `enter` | 确认筛选结果 |
| `esc` | 取消/清除搜索 |
| `q` | 退出 |

### shellman

Shell 别名、环境变量、自定义函数管理 TUI，基于 Bubble Tea 构建。读写家目录下的 `.{shell}_{alias,env,functions}`，按分类注释分组保存。不修改 `~/.zshrc` / `~/.bashrc`，请自行 source。

**文件约定：**

| 文件 | 内容 |
|------|------|
| `~/.zsh_alias` / `~/.bash_alias` | `alias name='cmd'` |
| `~/.zsh_env` / `~/.bash_env` | `export` / 赋值 / snippet / path |
| `~/.zsh_functions` / `~/.bash_functions` | `name() { ... }` |

保存时同类条目写在同一分类下：

```sh
# ===== Docker =====
alias dim='docker images'
alias dps='docker ps'
```

Env 支持四种形态：`export KEY=value`、`KEY=value`、nvm/bun 这类多行 snippet，以及按分类追加的 PATH。PATH 条目写成 `# path:`，保存时在文件末尾统一拼接：

```sh
# ===== Go =====
# path: $HOME/go/bin

# ===== local =====
# path: $HOME/.local/bin

export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"
```

已有的 `export PATH=$PATH:...` 读入时会拆成分类下的 path 条目；完整覆盖的 `export PATH=/usr/bin:...` 仍按普通 export 保留。

export / assign 可写多个备选值，列表里用 `tab` / `shift+tab` / 空格循环切换当前值（无备选时 `tab` 仍切标签页）。备选值以 `# alt:` 写在变量下一行：

```sh
export HTTP_PROXY=http://127.0.0.1:7890
# alt: http://127.0.0.1:1087
# alt: socks5://127.0.0.1:1080
```

```bash
# 使用（默认当前 $SHELL，目录 $HOME）
shellman

# 指定 shell 与目录
shellman -shell bash
shellman -dir /custom
```

**快捷键：**

| 按键 | 说明 |
|------|------|
| `1` / `2` / `3` | 切换 Alias / Env / Functions |
| `↑` `↓` / `j` `k` | 移动光标 |
| `tab` / `shift+tab` | Env 有备选值时切换当前值；否则切换标签页 |
| `空格` | Env 有备选值时切换当前值 |
| `a` | 新增 |
| `enter` / `e` | 编辑 |
| `d` | 删除（需确认） |
| `s` | 保存当前标签对应文件 |
| `r` | 从文件重载 |
| `o` | 切换 zsh / bash |
| `?` | 帮助 |
| `q` | 退出 |

表单中 `tab` 切字段，`ctrl+s` 应用，`esc` 取消。函数体和 snippet 用 textarea 编辑。

> 保存时会生成 `<文件>.bak` 备份。现有 `~/.zsh_aliases` 不会被读取，需要的话在 rc 里改成 `source ~/.zsh_alias` 等。

### occonfig

opencode 配置管理 TUI 工具，基于 Bubble Tea 构建。用于管理全局或项目的 `opencode.json`，写回时保留注释、键顺序和未编辑字段。

**功能：**
- **Provider**：增删改自定义 provider（`id` / `name` / `protocol` / `npm` / `options.baseURL` / `options.apiKey`）。协议可选 `openai` 或 `anthropic`，分别填入 npm 包 `@ai-sdk/openai-compatible` / `@ai-sdk/anthropic`（`npm` 仍可手动修改并保留原值）。配好 `baseURL` 和 `apiKey` 后按 `f`（或表单「从 API 拉取模型」）请求对应协议的 `/models` 并写入 `provider.models`；已有模型只补全空名称，variants 原样保留。新增且尚未配置模型时，`ctrl+s` 会自动拉取。`apiKey` 支持 `{env:VAR}`。按 `v` 管理 `models.variants`（`disabled` 与每行 `KEY=value` 的 options）；未在表单中暴露的键（如 `blacklist`）原样保留。
- **MCP**：管理 `local` / `remote` 两类 server。local 的 `command` 每行一个参数（例如 `sshtool`），可浏览可执行文件；另有 `environment`、`cwd`。remote 覆盖 `url`、`headers`、`oauth`。共用 `timeout`、`enabled`，列表中按空格快速启停。
- **Skills**：浏览全局 `~/.config/opencode/skills/*/SKILL.md`，校验 frontmatter（`name` / `description`）；按 `a` 从 zip URI 下载并解压到指定目录名，按 `d` 删除技能目录。
- **配置来源**：默认全局配置，按 `o` 可切换到从当前目录向上查找到的项目 `opencode.json`。

```bash
# 使用（默认全局 ~/.config/opencode/opencode.json）
occonfig

# 指定配置文件与技能目录
occonfig -config /path/to/opencode.json -skills-dir ~/.config/opencode/skills
```

**快捷键：**

| 按键 | 说明 |
|------|------|
| `1` / `2` / `3` | 切换 Provider / MCP / Skills 标签页 |
| `↑` `↓` / `j` `k` | 移动光标 |
| `a` | 新增（Skills 页为从 zip URI 安装） |
| `enter` / `e` | 编辑（Skills 页为查看全文） |
| `f` | 从当前 Provider 的 API 拉取模型 |
| `v` | 管理当前 Provider 的 variants |
| `d` | 删除（需确认） |
| `space` | 启用 / 禁用 MCP；variants 列表中禁用 / 启用 variant |
| `s` | 保存到文件 |
| `r` | 从文件重载 |
| `o` | 切换全局 / 项目配置来源 |
| `?` | 帮助 |
| `q` | 退出 |

**MCP local 配置命令：** 在表单中 Tab 到「浏览可执行文件」按钮按 `Enter`（或按 `ctrl+f`）打开文件选择器，选中后自动填入可执行文件路径，已有参数行会保留。

> 保存时会生成 `<配置文件>.bak` 备份，并将文件格式化为制表符缩进的 JSONC（opencode 兼容）。

### ansiman

Ansible 主机清单管理 TUI，基于 Bubble Tea 构建。管理默认清单和项目级 inventory（INI / YAML），覆盖主机、组、组变量。

**配置目录 `~/.config/ansiman/`：**

| 文件 | 内容 |
|------|------|
| `config` | `default_inventory=/path/to/hosts` |
| `projects` | 每行 `名称=路径`，与 config 分开 |

未配置时，默认路径回退 `ANSIBLE_INVENTORY` / ansible.cfg / `/etc/ansible/hosts`。按 `o` 打开来源页：左侧改默认路径，右侧管理项目列表。

```bash
# 使用（默认清单）
ansiman

# 指定清单文件
ansiman -file ./inventory.yml
```

**快捷键：**

| 按键 | 说明 |
|------|------|
| `1` / `2` / `3` | 切换 主机 / 组 / 变量 |
| `↑` `↓` / `j` `k` | 移动光标 |
| `a` | 新增 |
| `enter` / `e` | 编辑 |
| `d` | 删除（需确认） |
| `s` | 保存到文件 |
| `r` | 从文件重载 |
| `o` | 来源：默认路径 / 项目列表 |
| `?` | 帮助 |
| `q` | 退出 |

表单中 `tab` 切字段，`ctrl+s` 应用，`esc` 取消。主机额外变量与子组用 textarea，每行一条。

> 保存时会生成 `<清单文件>.bak` 备份。写回保持原格式（INI 或 YAML）。删除组时，组内主机移到 `ungrouped`。改名请删除后新增。

### hosts_manage

本机 hosts 文件管理 TUI，基于 Bubble Tea 构建。按分组管理 hosts 条目，只有启用的分组会写入系统 hosts 文件。

**文件约定：**

| 文件 | 内容 |
|------|------|
| `~/.config/hosts_manage/hosts.json` | 分组与条目配置（`-config` 可改） |
| `/etc/hosts` | 系统 hosts 文件（`-hosts` 可改） |

写入 `/etc/hosts` 时只会维护一个托管区块，区块外原有内容原样保留：

```text
# >>> hosts_manage >>>
# ===== local =====
127.0.0.1 foo.local  # 备注
# <<< hosts_manage <<<
```

```bash
# 使用（默认配置 ~/.config/hosts_manage/hosts.json，目标 /etc/hosts）
hosts_manage

# 指定配置与 hosts 文件
hosts_manage -config ./hosts.json -hosts ./hosts
```

**快捷键：**

| 按键 | 说明 |
|------|------|
| `1` / `2` | 切换 分组 / 条目 |
| `tab` / `shift+tab` | 切换标签页 |
| `↑` `↓` / `j` `k` | 移动光标 |
| `g` / `home`、`G` / `end` | 跳到首/末 |
| `space` | 分组页：启用 / 禁用当前分组 |
| `a` | 新增分组 / 条目 |
| `enter` / `e` | 编辑分组 / 条目 |
| `d` / `delete` | 删除（需确认；删除分组会同时删除组内条目） |
| `s` | 保存配置并更新 hosts |
| `r` | 从文件重载 |
| `?` | 帮助 |
| `q` | 退出 |

表单中 `tab` 切字段，`ctrl+s` 应用，`esc` 取消。条目格式为 IP + 主机名（多个主机名用空格分隔）+ 可选备注；编辑分组时名称只读，改名请删除后新增。

> 保存时会先生成 `<配置>.bak` 和 `<hosts>.bak` 备份，再写入配置与 hosts。禁用分组不会写入 hosts；写入 `/etc/hosts` 需要相应权限（权限不足时会报错，可用 `-hosts` 指定可写文件测试）。

### mtlsproxy

mTLS 证书验证 CLI。一次性探测目标，或监听明文端口当反向代理：浏览器不用装 p12，工具代持客户端证书去连 mTLS 服务。

```bash
# 终端控制台：添加多条转发配置，分别编辑、启动、停止和删除
mtlsproxy -tui

# 网页控制台：添加多条转发配置，分别编辑、启动、停止和删除
mtlsproxy -ui 127.0.0.1:9000

# 直接探测
mtlsproxy -target https://api.example.com:8443 -cert client.crt -key client.key -ca ca.crt

# HTTP 反向代理：浏览器打开 http://127.0.0.1:8000 即访问目标
mtlsproxy -listen 127.0.0.1:8000 -target https://api.example.com:8443 -cert client.crt -key client.key -ca ca.crt

# TCP 隧道（gRPC / 裸 TCP）：客户端连明文端口
mtlsproxy -tcp -listen 127.0.0.1:8000 -target host:50051 -alpn h2 -cert client.crt -key client.key -ca ca.crt

# 只检查本地证书（过期、私钥是否匹配、可选 CA 链）
mtlsproxy -inspect -cert client.crt -key client.key -ca ca.crt
```

**flag：**

| 参数 | 说明 |
|------|------|
| `-tui` | 启动终端控制台；可添加多条转发，enter/e 编辑，空格启停，d 删除 |
| `-ui` | 启动网页控制台，如 `127.0.0.1:9000`；页面上可添加多条转发，分别编辑、启动、停止和删除 |
| `-target` | 目标地址，如 `https://host:8443` |
| `-cert` / `-key` | 客户端证书与私钥；`-key` 省略则与 `-cert` 同一文件 |
| `-ca` | 校验服务端的 CA |
| `-listen` | 监听地址；只写端口时绑定 `127.0.0.1` |
| `-tcp` | TCP 字节流隧道，适用于 gRPC / 裸 TCP |
| `-alpn` | TLS ALPN，逗号分隔；gRPC 用 `h2` |
| `-inspect` | 不连服务端，只检查本地证书 |
| `-method` | 握手后再发 HTTP，如 `GET` |
| `-path` | HTTP 路径，默认 `/` |
| `-sni` | 覆盖 TLS ServerName |
| `-insecure` | 跳过服务端证书校验 |
| `-timeout` | 超时，默认 10s |
| `-json` | JSON 输出 |

`-listen` 默认 HTTP 反向代理（页面和 API）。`/__mtls/check` 只探测握手（失败 502），`/__mtls/health` 返回 `ok`。`-tcp` 为明文 TCP 隧道，客户端不用证书；gRPC 请加 `-alpn h2`，客户端连 `127.0.0.1:8000` 走 insecure/h2c。失败退出码 1。

`-ui` 模式内嵌独立 HTML，不依赖外部静态资源；证书既可以直接上传 PEM 文件（只进内存），也可以填写服务器上的路径。控制台可同时运行多条转发，每条配置独立编辑、启动、停止和删除；编辑运行中的配置会先停止它，保存后需重新启动；配置只保存在内存中，程序退出后清空。控制台建议只监听 `127.0.0.1`。

`-tui` 是终端版控制台，能力与网页版一致，但证书只支持选择服务器上的文件（不支持上传 PEM）。列表里 enter/e 编辑，空格启停，d 删除；编辑运行中的配置会先停止它。转发配置同样只保存在内存中，退出后清空。

| 按键 | 行为 |
|------|------|
| `↑` `k` / `↓` `j` | 移动光标 |
| `g` / `home`、`G` / `end` | 跳到首/末 |
| `a` | 新增转发配置，进入表单 |
| `enter` / `e` | 编辑当前转发配置 |
| `space` | 启动或停止当前转发 |
| `d` / `delete` | 删除当前转发（运行中会先停止），需确认 |
| `r` | 刷新状态 |
| `?` | 展开/收起帮助 |
| `q` / `ctrl+c` | 退出；有运行中的转发时需确认 |

表单内 `tab` / `shift+tab` 切换字段，`←→` / 空格 切换选项或勾选，`ctrl+o` 为当前证书/私钥/CA 字段选择文件（也可用表单底部按钮），`ctrl+s` 添加配置，`esc` 取消。

终端控制台的运行日志写到系统缓存目录下的 `mtlsproxy/mtlsproxy.log`（macOS 为 `~/Library/Caches/mtlsproxy/`，Linux 为 `~/.cache/mtlsproxy/`），不会打印到终端把界面冲乱；日志超过 5MB 时会在下次启动时清空。

### notifytool (MCP Server)

企业微信 / 钉钉群机器人消息 MCP Server。通过 stdio 运行，机器人 key 在启动时由命令行参数提供；发送的文本由 MCP 工具调用传入，@ 名单既可以在启动时配置成默认值，也可以在调用时传入，两者会合并去重。

```bash
notifytool -wecom-key <企业微信机器人key> -dingtalk-key <钉钉机器人access_token> -dingtalk-secret <钉钉加签secret> \
  -dingtalk-at-user-ids <默认@的userid>
```

两个 key 可以只配一个。`-wecom-key` / `-dingtalk-key` 也可以直接填完整 webhook URL。`-timeout` 设置 HTTP 超时，默认 10s。

| 参数 | 说明 |
|------|------|
| `-wecom-key` | 企业微信机器人 key 或完整 webhook URL |
| `-dingtalk-key` | 钉钉机器人 access_token 或完整 webhook URL |
| `-dingtalk-secret` | 钉钉加签 secret，未加签可省略 |
| `-wecom-mentioned-list` | 默认 @ 的企业微信 userid，多个用英文逗号分隔；`@all` 表示 @所有人 |
| `-wecom-mentioned-mobile-list` | 默认 @ 的企业微信手机号，逗号分隔；`@all` 表示 @所有人 |
| `-dingtalk-at-user-ids` | 默认 @ 的钉钉 userid，逗号分隔 |
| `-dingtalk-at-mobiles` | 默认 @ 的钉钉手机号，逗号分隔 |
| `-dingtalk-at-all` | 钉钉消息默认 @所有人 |
| `-sound` | 发送成功后默认在本机播放提示音；工具调用可用 `sound` 参数覆盖 |
| `-sound-file` | 默认提示音文件；macOS 默认 `/System/Library/Sounds/Glass.aiff`，Linux 用系统自带提示音 |
| `-timeout` | HTTP 请求超时，默认 `10s` |

启动参数里的默认名单会和工具调用时传入的名单合并，重复项只保留一次，默认名单排在前面。

提示音默认关闭：调用时传 `sound: true` 才会在本机响，`sound_file` 可指定自定义音频。想让所有通知都响，启动时加 `-sound`（`-sound-file` 可换音效）。播放是异步的，失败只写 stderr 日志，不影响消息发送结果。平台支持：macOS 用 `afplay`，Linux 用 `ffplay` 或 `paplay`，其它平台静默跳过。

钉钉机器人开启了「加签」时必须提供 `-dingtalk-secret`（安全设置里的 `SEC...`），工具会自动计算 `timestamp` 和 `sign`；也可以把 `access_token` 和 `secret` 一起放进完整 webhook URL，工具会自动拆分并移除 URL 中的 `secret`。未加签的机器人不需要该参数。

**可用工具：**
- `send_wecom_message` - 发送文本到企业微信群机器人
- `send_dingtalk_message` - 发送文本到钉钉群机器人

**send_wecom_message 参数：**
| 参数 | 必填 | 说明 |
|------|------|------|
| content | 是 | 文本内容 |
| mentioned_list | 否 | 企业微信 userid，多个用英文逗号分隔；传 `@all` 表示 @所有人 |
| mentioned_mobile_list | 否 | 手机号，多个用英文逗号分隔；传 `@all` 表示 @所有人 |
| sound | 否 | 是否在本机播放提示音，默认取启动参数 `-sound` |
| sound_file | 否 | 本机提示音文件路径，省略则用 `-sound-file` 或系统默认提示音 |

**send_dingtalk_message 参数：**
| 参数 | 必填 | 说明 |
|------|------|------|
| content | 是 | 文本内容 |
| at_mobiles | 否 | 手机号，多个用英文逗号分隔 |
| at_user_ids | 否 | 钉钉 userid，多个用英文逗号分隔 |
| is_at_all | 否 | 是否 @所有人（默认 false） |
| sound | 否 | 是否在本机播放提示音，默认取启动参数 `-sound` |
| sound_file | 否 | 本机提示音文件路径，省略则用 `-sound-file` 或系统默认提示音 |

钉钉文本消息需要内容里带 `@手机号` / `@userid` 才会显示 @，工具会自动把缺失的 @ 追加到文本末尾。成功返回 `{"platform":"wecom","errcode":0,"errmsg":"ok"}`，失败返回错误信息。

### sshtool (MCP Server)

SSH 远程命令执行 / 文件传输 MCP Server。调用时传入 SSH config 里的 Host 别名（`hostname`），自动读取 `HostName` / `User` / `Port` / `IdentityFile`。内置高危命令拦截。命令走 SSH session，上传下载走 SFTP。可通过 MCP 协议集成到 AI 助手或自动化工具中。

默认读取 `~/.ssh/config`，也可用 `-config` 指定其它文件。支持 `Include`。

**内置高危命令拦截（仅作用于 `runsshcommand_via_ssh`）：**

命令首词命中下面清单即被拒绝，共 62 个（会剥掉路径前缀，如 `/bin/rm` 等同 `rm`；大小写不敏感）：

| 分类 | 命令 |
|------|------|
| 文件删除 | `rm` `rmdir` `unlink` `shred` `truncate` |
| 磁盘 / 格式化 | `dd` `mkfs` `mke2fs` `mkfs.ext4` `mkfs.xfs` `mkfs.btrfs` |
| 关机 / 重启 | `shutdown` `reboot` `halt` `poweroff` `init` |
| 进程管理 | `kill` `killall` `pkill` `pkillall` |
| 提权 / sudoers | `sudo` `su` `doas` `visudo` |
| 用户 / 用户组 | `passwd` `chpasswd` `useradd` `usermod` `userdel` `groupadd` `groupmod` `groupdel` |
| 权限 / 属性 | `chmod` `chown` `chattr` `setfacl` |
| 挂载 / 交换分区 | `mount` `umount` `swapon` `swapoff` |
| 防火墙 / 网络工具 | `iptables` `nftables` `ufw` `firewall-cmd` `nc` `ncat` `socat` |
| 计划任务 | `crontab` `at` |
| 服务管理 | `systemctl` `service` |
| 下载 / 文件传输 | `wget` `curl` `ftp` `scp` `rsync` |
| Shell 内建 | `eval` `exec` `source` |
| 后台 / 会话 | `nohup` `screen` `tmux` |

另外，命令任意位置包含 shell 替换语法 `` ` ``、`$(`、`${` 也会被拒绝。命中时返回错误并说明原因，例如 `command "rm" is blocked for security reasons`、`command contains dangerous shell "$("`。

```bash
sshtool
# 或
sshtool -config ~/.ssh/config
```

`~/.ssh/config` 示例：

```
Host web
    HostName 10.0.0.1
    User deploy
    Port 2222
    IdentityFile ~/.ssh/id_ed25519
```

之后工具只需传 `hostname=web`。

**操作日志（可选）：**

传 `-logdir` 开启操作日志，省略则不记录：

```bash
sshtool -logdir ~/.local/state/ssh-mcp/logs
```

每个 Host 别名一个 `<别名>.log` 文件（别名中不安全的字符替换为 `_`），按时间顺序追加，一行一条记录，字段用 Tab 分隔：

```
2026-12-06 12:34:56 +0800	web	runsshcommand	deploy@10.0.0.1:2222	cmd=uptime	exit=0
2026-12-06 12:35:10 +0800	web	uploadfile	deploy@10.0.0.1:2222	local=/tmp/src	remote=/srv/src	bytes=2048	files=3
2026-12-06 12:35:40 +0800	web	downloadfile	deploy@10.0.0.1:2222	local=/tmp/dst	remote=/srv/dst	error=remote file not found
```

- 列依次为：时间、Host 别名、操作、目标（`user@host:port`）、其余明细
- 命令记录 `cmd` 和 `exit`，被拦截或执行失败时附带 `error`
- 文件传输记录 `local`、`remote`（成功时为实际落盘路径），以及 `bytes` / `files` / `skipped`
- 命令里的制表符、换行会转义成 `\t`、`\n`，保证一条记录一行
- 日志目录权限 `0700`，日志文件权限 `0600`

**可用工具：**
- `runsshcommand_via_ssh` - 在远程主机执行命令
- `uploadfile_via_ssh` - 通过 SFTP 上传本地文件或目录（目录自动递归）
- `downloadfile_via_ssh` - 通过 SFTP 下载远程文件或目录（目录自动递归）

**公共参数：**
| 参数 | 必填 | 说明 |
|------|------|------|
| hostname | 是 | SSH config 的 Host 别名；未配置时也可填真实主机名 / IP |
| user | 否 | SSH 用户名（覆盖 config 的 User） |
| port | 否 | SSH 端口（覆盖 config 的 Port，默认 22） |
| password | 否 | SSH 密码（可选；默认用 IdentityFile 或 `~/.ssh/id_*`） |
| key_path | 否 | SSH 私钥路径（覆盖 config 的 IdentityFile） |
| timeout | 否 | 连接超时秒数（覆盖 config 的 ConnectTimeout，默认 30） |

**runsshcommand_via_ssh 额外参数：**
| 参数 | 必填 | 说明 |
|------|------|------|
| command | 是 | 要执行的命令 |

**uploadfile_via_ssh / downloadfile_via_ssh 额外参数：**
| 参数 | 必填 | 说明 |
|------|------|------|
| local_path | 是 | 本地文件或目录路径 |
| remote_path | 是 | 远程文件或目录路径。上传时若目标是目录（已存在或以 `/` 结尾），自动拼接本地文件/目录名 |
| overwrite | 否 | 目标已存在时是否覆盖（默认 false） |
| create_dirs | 否 | 单文件传输时是否创建缺失的父目录（默认 false） |

目录会自动递归传输并创建缺失目录、保留权限；符号链接等特殊文件会跳过，结果中的 `skipped` 为跳过数量，`files` 为传输文件数。默认不覆盖已有文件（递归时只要有任一目标文件已存在就会在传输前报错）。

## 构建

```bash
# 构建所有工具
make

# 构建 Linux 版本
make linux

# 所有 TUI 工具中文版（默认即中文，等价于 make）
make build-zhcn

# 所有 TUI 工具英文版，输出为 <bin>-en（如 bin/clitool/sshman-en）
make build-en

# 单个工具英文版，如 make build-sshman-en / build-occonfig-en / build-mtlsproxy-en
make build-<target>-en

# 清理
make clean
```

TUI 工具文案为中英双语，编译期选择：默认（`make` / `make build-zhcn`）编译中文版，`make build-en` 通过 `-ldflags "-X main.lang=en"`（及各 internal 包的 `-X`）链接出英文版，二进制名加 `-en` 后缀，两个语言版可共存。

## 环境要求

- Go 1.26+（markdown2pdf、docx2markdown、occonfig 需要）
- Chrome/Chromium (markdown2pdf 需要)

## 开源协议

本项目采用 [WTFPL](LICENSE)（Do What The Fuck You Want To Public License）协议。
