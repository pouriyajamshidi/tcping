<div align="center" style="width: 100%;">
 <img alt="tcping" src="../Artwork/tcping_avatar_v3.jpeg" style="width:70%;">
</div>

# TCPING

![Download](https://img.shields.io/github/downloads/pouriyajamshidi/tcping/total.svg?label=DOWNLOADS&logo=github)
![Docker Pulls](https://img.shields.io/docker/pulls/pouriyajamshidi/tcping)
![CodeFactor](https://www.codefactor.io/repository/github/pouriyajamshidi/tcping/badge)
![Go](https://github.com/pouriyajamshidi/tcping/actions/workflows/codeql-analysis.yml/badge.svg)
![Tests](https://github.com/pouriyajamshidi/tcping/actions/workflows/test.yml/badge.svg)
![Release](https://github.com/pouriyajamshidi/tcping/actions/workflows/release.yml/badge.svg)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/pouriyajamshidi/tcping)
![Latest release](https://img.shields.io/github/v/release/pouriyajamshidi/tcping)
[![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

一个跨平台的 ping 程序，使用 `TCP`、`UDP` 或 `HTTP(S)` 代替 `ICMP`，灵感来自 Linux 的 ping 工具。

如果 tcping 为您节省了时间，欢迎[赞助此项目](https://github.com/sponsors/pouriyajamshidi)。

> [!TIP]
> 本文档也提供 [English](../../README.md)、[日本語](README.ja.md)、[한국어](README.ko.md)、[فارسی](README.fa.md)、[Deutsch](README.de.md)、[Français](README.fr.md)、[Nederlands](README.nl.md)、[Español](README.es.md) 版本。

- 在 `ICMP` 被阻止时像 `ping` 一样工作，通过 `TCP`、`HTTP(S)` 或 `UDP` 进行探测。
- 报告丢包率、延迟统计（最小值、平均值、最大值、标准差），以及最长的正常运行时间和停机时间。
- 随时按下 `Enter` 键即可打印统计信息，而无需停止程序。
- 支持 **彩色**、**纯文本**、**JSON**、**CSV** 或 **sqlite3** 输出，也可以将指标发送到 **OTLP**（Prometheus、Grafana Alloy、OpenTelemetry Collector）和 **InfluxDB**。
- 检查 `HTTP(S)` 状态码、TLS 版本和加密套件、证书到期时间，以及连接、TLS 和首字节耗时。
- 在失败后（`-r`）或每次探测时（`--resolve-every-probe`）重新解析主机名，并显示查询耗时，适用于测试 DNS 负载均衡和 GSLB。
- 可以选择来源接口、超时、间隔、DNS 服务器、代理，以及 `IPv4` 或 `IPv6`。
- 在运行期间详细报告所有 _成功_ 和 _不成功_ 的事件。
- 支持可用标志和网络接口的自动补全。

---

## 目录

- [演示](#演示)
- [下载与安装](#下载与安装)
- [用法](#用法)
- [标志](#标志)
- [贡献](#贡献)
- [帮助项目](#帮助项目)
- [许可证](#许可证)

---

## 演示

### 基本用法

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>点击查看更多演示</b></summary>

### 带时间戳的 IPv4 探测（`-D -4`）

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### 纯文本输出，仅在按下 Enter 时显示统计信息（`--no-color --no-stats`）

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### 重试主机名查找（`-r`）

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### JSON 输出（`-j --pretty`）

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### 将 JSON 流式发送到收集器（`--json-url --json-server`）

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### 主机名解析耗时（`--resolve-every-probe`）

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### 来源接口（`-I`）

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### HTTP(S) 探测

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### HTTP(S) 探测详情（`-v`）

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### 跳过证书验证（`--insecure`）

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### 通过代理探测（`--proxy`）

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### 对 UDP 服务器进行 UDP 探测（`--udp-server`）

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### 仅显示失败的探测（`--failures-only`）

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## 下载与安装

| 平台           | 安装方式                                                                                   |
| -------------- | ------------------------------------------------------------------------------------------ |
| Windows        | `winget install pj.tcping`                                                                 |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                  |
| Linux          | [软件源](#linux-软件源)、一键安装，或下方的软件包文件                                      |
| BSD            | [发布页面](https://github.com/pouriyajamshidi/tcping/releases/latest/)上的预编译可执行文件 |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                        |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                    |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                   |

所有平台和架构的静态可执行文件都位于[发布页面](https://github.com/pouriyajamshidi/tcping/releases/latest/)。

> [!NOTE]
> Windows 上不支持 `--sqlite`，而且 Windows Defender 可能会误报（这在 Go 程序中很常见，请参阅 [Go 常见问题](https://go.dev/doc/faq#virus)）。

### Linux 软件源

添加软件源后，您的软件包管理器就会负责安装和更新。

**Debian / Ubuntu**：

```bash
sudo install -d /etc/apt/keyrings &&
  sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.gpg -o /etc/apt/keyrings/pouriyajamshidi.gpg &&
  echo "deb [signed-by=/etc/apt/keyrings/pouriyajamshidi.gpg] https://packages.thegraynode.io/deb ./" | sudo tee /etc/apt/sources.list.d/pouriyajamshidi.list &&
  sudo apt update &&
  sudo apt install tcping
```

**Fedora / RHEL / CentOS**：

```bash
sudo curl -fsSL https://packages.thegraynode.io/rpm/pouriyajamshidi.repo -o /etc/yum.repos.d/pouriyajamshidi.repo &&
  sudo dnf install tcping
```

**Alpine**：

```bash
sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.rsa.pub -o /etc/apk/keys/pouriyajamshidi.rsa.pub &&
  echo "https://packages.thegraynode.io/apk" | sudo tee -a /etc/apk/repositories &&
  sudo apk update &&
  sudo apk add tcping
```

**Arch / Manjaro（AUR）**：

```bash
yay -S pj.tcping
```

> [!NOTE]
> AUR 软件包尚未发布，因为 AUR 目前已关闭注册。在此之前，请使用 `.pkg.tar.zst` 软件包文件或一键安装。

<details>
<summary><b>Linux 一键安装</b></summary>

```bash
cd /tmp &&
  ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/') &&
  curl -fLO "https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-linux-$ARCH.tar.gz" &&
  tar -xf "tcping-linux-$ARCH.tar.gz" &&
  sudo install tcping /usr/local/bin/ &&
  tcping --version
```

</details>

<details>
<summary><b>Linux 软件包文件（.deb、.rpm、.pkg.tar.zst、.apk）</b></summary>

从[发布页面](https://github.com/pouriyajamshidi/tcping/releases/latest/)下载适合您发行版的软件包（在 ARM 上请把 `amd64` 换成 `arm64`）：

| 发行版               | 软件包                     | 安装                                                |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian、Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora、RHEL、CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch、Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

这四种软件包都会安装 `tcping` 及其 Shell 补全。如果没有安装 `dnf`，请使用 `yum`。

</details>

<details>
<summary><b>手动安装、Nix、Docker、x-cmd 以及从源代码构建</b></summary>

**Windows（手动）**：解压[发布页面](https://github.com/pouriyajamshidi/tcping/releases/latest/)上的 zip 文件，并将 `tcping.exe` 放到 `PATH` 中的某个文件夹里（例如 `C:\Windows\System32`）。

**BSD / Linux（手动）**：

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix**：

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # 无需安装直接运行
nix profile install github:pouriyajamshidi/tcping         # 安装并附带补全
```

**Docker**：

```bash
docker pull pouriyajamshidi/tcping:latest
# 或者使用 GitHub 容器注册表
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd**：

```bash
x tcping example.com 80   # 无需安装直接运行
```

**从源代码构建**：

```bash
make build   # 可执行文件会放在 build/ 中
```

</details>

<details>
<summary><b>Shell 补全（bash、zsh、fish、PowerShell）</b></summary>

Homebrew、Nix 和 Linux 软件包会为您安装补全。否则，请使用 `--completions <shell>` 生成补全，然后重新启动您的 Shell：

- **bash**：
  ```bash
  tcping --completions bash | sudo tee /usr/share/bash-completion/completions/tcping >/dev/null
  ```
- **zsh**：
  ```bash
  tcping --completions zsh | sudo tee /usr/share/zsh/site-functions/_tcping >/dev/null
  ```
- **fish**：
  ```bash
  mkdir -p ~/.config/fish/completions &&
    tcping --completions fish > ~/.config/fish/completions/tcping.fish
  ```
- **PowerShell**（单横线标志需要 PowerShell 7）：
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## 用法

给 **tcping** 一个目标和一个端口即可开始探测：

```bash
tcping www.example.com 443
tcping www.example.com:443          # 也可以使用 主机:端口 格式
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # 为 shell 给 IPv6 方括号加上引号
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # 明确指定 TCP
```

常用选项：

```bash
tcping www.example.com 443 -c 5            # 5 次探测后停止
tcping www.example.com 443 -i 2 -t 5       # 间隔 2 秒，超时 5 秒
tcping www.example.com 443 -I eth2         # 从指定接口探测
tcping www.example.com 443 -4              # 强制使用 IPv4（或用 -6 强制使用 IPv6）
tcping www.example.com 443 -D              # 添加时间戳
tcping www.example.com 443 -r 5            # 5 次失败后重新解析 DNS
```

输出格式：

```bash
tcping www.example.com 443 -j              # JSON（加上 --pretty 可美化）
tcping www.example.com 443 --no-color      # 纯文本
tcping www.example.com 443 --csv out.csv   # CSV 文件
tcping www.example.com 443 --sqlite out.db # sqlite3 数据库
```

使用 Docker：

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> 在 tcping 运行时按 `Enter` 键，可以在不停止程序的情况下打印当前的统计信息。

和 `ping` 一样，只要有一次探测成功，**tcping** 就以 `0` 退出；如果全部失败，则以 `1` 退出。因此您可以在脚本中使用它：`tcping -c 1 www.example.com 443 && echo up`。

### HTTP(S)

传入 URL 即可通过 HTTP(S) 探测。默认情况下，tcping 只读取响应头，不读取正文，并使用端口 `80` 或 `443`，除非您另外指定：

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # HTTP/TLS 详情和耗时
tcping https://self-signed.example.com --insecure   # 跳过证书检查
tcping https://www.example.com --full-page -v       # 测量整个页面的下载耗时
```

### 代理

使用 `--proxy` 可以通过 `http://`、`https://`、`socks5://` 或 `socks5h://` 代理发送 TCP 和 HTTP(S) 探测。代理环境变量（`HTTP_PROXY`、`HTTPS_PROXY`、`NO_PROXY`）会被忽略。

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

您也可以用 `ssh -D 1080 bastion.example.com` 通过 SSH 快速打开一个 SOCKS5 代理。

代理会自己解析目标的主机名，所以 `-r` 和 `--resolve-every-probe` 不能与 `--proxy` 一起使用，而 `-4`、`-6`、`--dns-server` 和 `--insecure` 作用于到代理的连接。UDP 探测不使用代理。

### UDP

由于 UDP 没有握手，只有对方回应时探测才算成功。请在目标机器上运行 `--udp-server`，它会把探测原样回送：

```bash
# 在目标机器上
tcping --udp-server 0.0.0.0 9999

# 在进行探测的机器上
tcping udp://target.example.com 9999 -v
```

使用 `-v` 时，每个回复都会打印其探测编号，这样您就能发现丢失的数据包。在 Linux、macOS 和 BSD 上，被拒绝的端口会报告 `port unreachable`（在 Windows 上，Go 会屏蔽该错误，因此被拒绝的探测会显示为超时）。

### 将 JSON 流式发送到服务器

使用 `--json-url`，每个 JSON 事件发生时就会被 `POST` 到一个 HTTP 端点（无需再加上 `-j`）。如果您想要一个把事件打印到 `stdout` 的内置接收端，请在负责收集的机器上运行 `--json-server`：

```bash
# 在负责收集的机器上
tcping --json-server 0.0.0.0 8000 > events.jsonl

# 在进行探测的机器上
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

如果收集器宕机或返回 5xx/429，tcping 会继续探测，并默认缓存最多 `10,000` 个未发送的事件（可用 `--max-unsent` 更改）。

### 指标（OTLP 和 InfluxDB）

将探测和定期统计信息作为指标发送到 Prometheus、Grafana Alloy、OpenTelemetry Collector 或 InfluxDB：

```bash
# 通过 OTLP 发送到 Prometheus（以 --web.enable-otlp-receiver 启动）
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# 通过 OTLP 发送到 Alloy / OpenTelemetry Collector（可选认证请求头）
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 或 v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

每台机器用 `source` 标签标识自己（默认是它的主机名，也可以设置 `--source-label`）。所有指标名称、查询以及可直接运行的 Grafana 环境，请参阅 [docs/observability](../observability/README.md)。

---

## 标志

标志可以放在目标之前或之后，可以使用一个或两个短横线（`-c 5` 和 `--c 5` 相同）。运行 `tcping -h` 可查看完整的帮助文本。

### 探测

| 标志            | 默认值               | 描述                                                                   |
| --------------- | -------------------- | ---------------------------------------------------------------------- |
| `-c <n>`        | 无限制               | 在 `<n>` 次探测后停止                                                  |
| `-i <seconds>`  | `1`                  | 探测之间的间隔（允许小数，例如 `0.5`）                                 |
| `-t <seconds>`  | `1`（HTTP/S 为 `3`） | 每次探测的超时（`0` 表示无限）                                         |
| `-4`            |                      | 强制使用 IPv4                                                          |
| `-6`            |                      | 强制使用 IPv6                                                          |
| `-I <name\|IP>` |                      | 用于探测和 DNS 的来源接口名称或 IP 地址                                |
| `--proxy <URL>` |                      | 用于 TCP 和 HTTP(S) 的代理 URL（`http`、`https`、`socks5`、`socks5h`） |

> [!TIP]
> 如果未指定 `-4` 或 `-6`，tcping 会自动选择一个可达的地址族。使用 `-I` 时，以该接口的地址族为准。

### 名称解析

| 标志                      | 默认值   | 描述                                                      |
| ------------------------- | -------- | --------------------------------------------------------- |
| `-r <n>`                  | 从不     | 在连续 `<n>` 次失败后重新解析主机名                       |
| `--resolve-every-probe`   |          | 在每次探测前解析主机名（优先于 `-r`）                     |
| `--dns-server <IP>`       | 系统默认 | 自定义 DNS 服务器（`IP`、`IP:port` 或 `[IPv6]:port`）     |
| `--dns-timeout <seconds>` | `2`      | DNS 查询超时（`0` 表示无限）                              |

### HTTP(S)

| 标志           | 默认值 | 描述                                                |
| -------------- | ------ | --------------------------------------------------- |
| `--insecure`   |        | 对 `https://` 目标和代理跳过 TLS 证书检查           |
| `--full-page`  |        | 下载完整的 HTTP(S) 响应正文（不获取页面引用的文件） |

### 终端输出

| 标志                    | 默认值 | 描述                                                  |
| ----------------------- | ------ | ----------------------------------------------------- |
| `-v`                    |        | 显示 HTTP(S)（TLS、耗时）和 UDP（探测编号）的额外详情 |
| `-D`                    |        | 为每次探测显示时间戳                                  |
| `--show-source-address` |        | 显示每次探测所用的来源 IP 和端口                      |
| `--failures-only`       |        | 仅打印失败的探测（成功的探测仍会被计数）              |
| `--no-stats`            |        | 退出时不显示统计摘要（按 `Enter` 仍会显示）           |
| `--no-color`            |        | 关闭彩色输出                                          |

### 文件和 JSON 输出

| 标志                 | 默认值 | 描述                                               |
| -------------------- | ------ | -------------------------------------------------- |
| `-j`                 |        | 以 JSON 格式输出                                   |
| `--pretty`           |        | 美化 JSON（需要 `-j` 或 `--json-url`）             |
| `--json-url <URL>`   |        | 将每个 JSON 事件 `POST` 到 HTTP 服务器             |
| `--csv <file>`       |        | 将探测保存为 CSV（统计信息文件带有 `_stats` 后缀） |
| `--csv-no-timestamp` |        | `--csv` 的文件名不加日期/时间后缀                  |
| `--sqlite <file>`    |        | 将输出保存到 sqlite3 数据库（Windows 上不可用）    |

### 指标

| 标志                         | 默认值  | 描述                                                                   |
| ---------------------------- | ------- | ---------------------------------------------------------------------- |
| `--otlp <URL>`               |         | 将指标发送到 OTLP HTTP 端点                                            |
| `--otlp-header <header>`     |         | 额外的 OTLP 请求头，格式为 `"Name: value"`（或设置 `OTLP_HEADER`）     |
| `--influxdb <URL>`           |         | 将指标写入 InfluxDB v2 或 v3 服务器                                    |
| `--influxdb-org <org>`       |         | InfluxDB 组织（使用 `--influxdb` 时必需）                              |
| `--influxdb-bucket <bucket>` |         | InfluxDB 存储桶（使用 `--influxdb` 时必需）                            |
| `--influxdb-token <token>`   |         | InfluxDB API 令牌（使用 `--influxdb` 时必需；或设置 `INFLUXDB_TOKEN`） |
| `--stats-interval <seconds>` | `10`    | 向 OTLP 或 InfluxDB 发送统计摘要的频率                                 |
| `--send-interval <seconds>`  | `5`     | 指标发往 OTLP 或 InfluxDB 前的最长等待时间，满一批会提前发送           |
| `--max-unsent <n>`           | `10000` | 远程服务器宕机时最多缓存的结果数（`--json-url`/OTLP/Influx）           |
| `--source-label <name>`      | 主机名  | 附加到 JSON 事件和远程指标的机器名称                                   |

> [!NOTE]
> - 统计信息随探测一起发送，因此较长的 `-i` 会使其延迟。
> - `--max-unsent` 每 `10,000` 个结果最多占用约 5 MB 内存。如需应对更长的宕机，请调大该值，否则最旧的结果可能会被丢弃。

### 监听

| 标志            | 默认值 | 描述                                             |
| --------------- | ------ | ------------------------------------------------ |
| `--udp-server`  |        | 监听并回送 UDP 数据报（不进行探测）              |
| `--json-server` |        | 监听并打印收到的 `--json-url` 事件（不进行探测） |

### 通用

| 标志                    | 默认值 | 描述                                                |
| ----------------------- | ------ | --------------------------------------------------- |
| `-h`                    |        | 显示帮助并退出                                      |
| `--version`             |        | 显示版本并退出                                      |
| `-u`                    |        | 检查更新并退出                                      |
| `--completions <shell>` |        | 打印补全脚本（`bash`、`zsh`、`fish`、`powershell`） |

---

## 贡献

欢迎提交拉取请求和错误报告！未解决的问题：![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg)。

如何运行检查、在模拟的丢包/延迟下测试以及创建拉取请求，请参阅 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 帮助项目

如果 tcping 对您有用，请考虑分享它或支持该项目：

- 请我喝杯咖啡：[![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub 赞助：[![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### 赞助商

在工作中使用 tcping 吗？[通过企业档位赞助](https://github.com/sponsors/pouriyajamshidi)，即可在此处展示您的公司徽标。

## 许可证

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
