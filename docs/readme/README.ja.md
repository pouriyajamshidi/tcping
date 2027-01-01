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

`ICMP` の代わりに `TCP`、`UDP`、`HTTP(S)` を使う、Linux の ping ツールにヒントを得たクロスプラットフォームの ping プログラムです。

tcping で時間を節約できたら、[プロジェクトのスポンサーになる](https://github.com/sponsors/pouriyajamshidi)こともご検討ください。

> [!TIP]
> このドキュメントは [English](../../README.md)、[中文](README.cn.md)、[한국어](README.ko.md)、[فارسی](README.fa.md)、[Deutsch](README.de.md)、[Français](README.fr.md)、[Nederlands](README.nl.md)、[Español](README.es.md) でも読めます。

- `ICMP` がブロックされていても `ping` のように使え、`TCP`、`HTTP(S)`、`UDP` でプローブします。
- パケットロス率、遅延の統計（最小値、平均値、最大値、標準偏差）、最も長い稼働時間とダウンタイムを報告します。
- `Enter` キーを押すと、プログラムを止めずにいつでも統計情報を表示できます。
- **カラー**、**プレーンテキスト**、**JSON**、**CSV**、**sqlite3** で出力できます。メトリクスを **OTLP**（Prometheus、Grafana Alloy、OpenTelemetry Collector）や **InfluxDB** に送ることもできます。
- `HTTP(S)` のステータスコード、TLS のバージョンと暗号スイート、証明書の有効期限、そして接続、TLS、最初のバイトまでの時間を調べます。
- 失敗の後（`-r`）やプローブのたびに（`--resolve-every-probe`）ホスト名を再解決し、問い合わせにかかった時間も表示します。DNS ロードバランシングや GSLB のテストに便利です。
- 送信元インターフェース、タイムアウト、間隔、DNS サーバー、プロキシ、`IPv4` か `IPv6` かを選べます。
- 実行中のすべての _成功_ および _失敗_ したイベントを詳しくレポートします。
- 利用可能なフラグやインターフェースの自動補完に対応しています。

---

## 目次

- [デモ](#デモ)
- [ダウンロードとインストール](#ダウンロードとインストール)
- [使い方](#使い方)
- [フラグ](#フラグ)
- [コントリビュート](#コントリビュート)
- [プロジェクトを支援する](#プロジェクトを支援する)
- [ライセンス](#ライセンス)

---

## デモ

### 基本的な使い方

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>クリックして他のデモを見る</b></summary>

### タイムスタンプ付きの IPv4 プローブ（`-D -4`）

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### プレーンテキスト出力で、Enter を押したときだけ統計情報を表示（`--no-color --no-stats`）

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### ホスト名の再解決（`-r`）

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### JSON 出力（`-j --pretty`）

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### JSON をコレクターへストリーミング（`--json-url --json-server`）

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### ホスト名の解決にかかった時間（`--resolve-every-probe`）

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### 送信元インターフェース（`-I`）

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### HTTP(S) プローブ

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### HTTP(S) プローブの詳細（`-v`）

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### 証明書の検証をスキップ（`--insecure`）

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### プロキシ経由のプローブ（`--proxy`）

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### UDP サーバーへの UDP プローブ（`--udp-server`）

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### 失敗したプローブだけを表示（`--failures-only`）

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## ダウンロードとインストール

| プラットフォーム | インストール方法                                                                                 |
| ---------------- | ------------------------------------------------------------------------------------------------ |
| Windows          | `winget install pj.tcping`                                                                       |
| macOS            | `brew install pouriyajamshidi/tap/tcping`                                                        |
| Linux            | [リポジトリ](#linux-のリポジトリ)、ワンコマンドインストール、または下のパッケージファイル        |
| BSD              | [リリースページ](https://github.com/pouriyajamshidi/tcping/releases/latest/)のビルド済みバイナリ |
| Nix              | `nix profile install github:pouriyajamshidi/tcping`                                              |
| Docker           | `docker run -it pouriyajamshidi/tcping example.com 443`                                          |
| Go (`1.27.5+`)   | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                         |

すべてのプラットフォームとアーキテクチャ向けの静的バイナリは[リリースページ](https://github.com/pouriyajamshidi/tcping/releases/latest/)にあります。

> [!NOTE]
> Windows では `--sqlite` を使えません。また、Windows Defender が誤検知することがあります（Go のバイナリではよくあることです。[Go の FAQ](https://go.dev/doc/faq#virus) を見てください）。

### Linux のリポジトリ

リポジトリを追加すれば、パッケージマネージャーがインストールとアップデートをしてくれます。

**Debian / Ubuntu:**

```bash
sudo install -d /etc/apt/keyrings &&
  sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.gpg -o /etc/apt/keyrings/pouriyajamshidi.gpg &&
  echo "deb [signed-by=/etc/apt/keyrings/pouriyajamshidi.gpg] https://packages.thegraynode.io/deb ./" | sudo tee /etc/apt/sources.list.d/pouriyajamshidi.list &&
  sudo apt update &&
  sudo apt install tcping
```

**Fedora / RHEL / CentOS:**

```bash
sudo curl -fsSL https://packages.thegraynode.io/rpm/pouriyajamshidi.repo -o /etc/yum.repos.d/pouriyajamshidi.repo &&
  sudo dnf install tcping
```

**Alpine:**

```bash
sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.rsa.pub -o /etc/apk/keys/pouriyajamshidi.rsa.pub &&
  echo "https://packages.thegraynode.io/apk" | sudo tee -a /etc/apk/repositories &&
  sudo apk update &&
  sudo apk add tcping
```

**Arch / Manjaro (AUR):**

```bash
yay -S pj.tcping
```

> [!NOTE]
> AUR の新規登録が現在停止しているため、AUR パッケージはまだ公開されていません。それまでは `.pkg.tar.zst` のパッケージファイルかワンコマンドインストールを使ってください。

<details>
<summary><b>Linux のワンコマンドインストール</b></summary>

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
<summary><b>Linux のパッケージファイル（.deb、.rpm、.pkg.tar.zst、.apk）</b></summary>

お使いのディストリビューション用のパッケージを[リリースページ](https://github.com/pouriyajamshidi/tcping/releases/latest/)からダウンロードします（ARM では `amd64` を `arm64` に置き換えてください）。

| ディストリビューション | パッケージ                 | インストール                                        |
| ---------------------- | -------------------------- | --------------------------------------------------- |
| Debian、Ubuntu         | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora、RHEL、CentOS   | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch、Manjaro          | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine                 | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

4 種類のパッケージはどれも、`tcping` と Shell 補完の両方をインストールします。`dnf` がない場合は `yum` を使ってください。

</details>

<details>
<summary><b>手動インストール、Nix、Docker、x-cmd、ソースからのビルド</b></summary>

**Windows（手動）**: [リリースページ](https://github.com/pouriyajamshidi/tcping/releases/latest/)の zip を展開し、`tcping.exe` を `PATH` 上のフォルダ（たとえば `C:\Windows\System32`）に置きます。

**BSD / Linux（手動）**:

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix:**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # インストールせずに実行
nix profile install github:pouriyajamshidi/tcping         # 補完付きでインストール
```

**Docker:**

```bash
docker pull pouriyajamshidi/tcping:latest
# または GitHub Container Registry から
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd:**

```bash
x tcping example.com 80   # インストールせずにそのまま実行
```

**ソースからビルド**:

```bash
make build   # バイナリは build/ に作られます
```

</details>

<details>
<summary><b>Shell 補完（bash、zsh、fish、PowerShell）</b></summary>

Homebrew、Nix、Linux のパッケージは補完もインストールします。そうでない場合は、`--completions <shell>` で生成し、Shell を起動し直してください。

- **bash:**
  ```bash
  tcping --completions bash | sudo tee /usr/share/bash-completion/completions/tcping >/dev/null
  ```
- **zsh:**
  ```bash
  tcping --completions zsh | sudo tee /usr/share/zsh/site-functions/_tcping >/dev/null
  ```
- **fish:**
  ```bash
  mkdir -p ~/.config/fish/completions &&
    tcping --completions fish > ~/.config/fish/completions/tcping.fish
  ```
- **PowerShell**（ハイフン 1 つのフラグには PowerShell 7 が必要です）:
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## 使い方

**tcping** にターゲットとポートを渡すと、プローブを始めます。

```bash
tcping www.example.com 443
tcping www.example.com:443          # ホスト:ポート の形式も使えます
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # IPv6 の角括弧はシェル用に引用符で囲みます
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # TCP を明示
```

よく使うオプション:

```bash
tcping www.example.com 443 -c 5            # 5 回プローブして停止
tcping www.example.com 443 -i 2 -t 5       # 間隔 2 秒、タイムアウト 5 秒
tcping www.example.com 443 -I eth2         # 指定したインターフェースからプローブ
tcping www.example.com 443 -4              # IPv4 を強制（IPv6 は -6）
tcping www.example.com 443 -D              # タイムスタンプを付ける
tcping www.example.com 443 -r 5            # 5 回失敗したら DNS を再解決
```

出力形式:

```bash
tcping www.example.com 443 -j              # JSON（--pretty で整形）
tcping www.example.com 443 --no-color      # プレーンテキスト
tcping www.example.com 443 --csv out.csv   # CSV ファイル
tcping www.example.com 443 --sqlite out.db # sqlite3 データベース
```

Docker の場合:

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> tcping の実行中に `Enter` キーを押すと、止めずに現在の統計情報を表示できます。

`ping` と同じように、**tcping** は 1 回でもプローブに成功すれば `0`、1 回も成功しなければ `1` で終了します。そのためスクリプトでも使えます: `tcping -c 1 www.example.com 443 && echo up`

### HTTP(S)

URL を渡すと HTTP(S) でプローブします。デフォルトでは、tcping はレスポンスのヘッダーだけを読み、本文は読みません。ポートは、別のものを指定しない限り `80` か `443` を使います。

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # HTTP/TLS の詳細と時間
tcping https://self-signed.example.com --insecure   # 証明書のチェックを省略
tcping https://www.example.com --full-page -v       # ページ全体のダウンロード時間を計測
```

### プロキシ

`--proxy` を使うと、TCP と HTTP(S) のプローブを `http://`、`https://`、`socks5://`、`socks5h://` のプロキシ経由で送れます。プロキシの環境変数（`HTTP_PROXY`、`HTTPS_PROXY`、`NO_PROXY`）は無視されます。

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

`ssh -D 1080 bastion.example.com` で、SSH 経由の SOCKS5 プロキシを手早く開くこともできます。

ターゲットのホスト名はプロキシが自分で解決するので、`-r` と `--resolve-every-probe` はプロキシと一緒には使えません。一方、`-4`、`-6`、`--dns-server`、`--insecure` はプロキシへの接続に適用されます。UDP のプローブはプロキシを使いません。

### UDP

UDP にはハンドシェイクがないので、相手が応答したときだけプローブが成功します。ターゲットのマシンで `--udp-server` を動かすと、プローブをそのまま返します。

```bash
# ターゲットのマシンで
tcping --udp-server 0.0.0.0 9999

# プローブするマシンで
tcping udp://target.example.com 9999 -v
```

`-v` を付けると、応答ごとにプローブの番号が表示されるので、失われたパケットが分かります。拒否されたポートは、Linux、macOS、BSD では `port unreachable` と報告されます（Windows では Go がこのエラーを抑止するため、拒否されたプローブは代わりにタイムアウトします）。

### JSON をサーバーへストリーミングする

`--json-url` を渡すと、JSON のイベントが起きるたびに HTTP エンドポイントへ `POST` します（`-j` を付ける必要はありません）。イベントを `stdout` に出力する組み込みの受信側が必要なら、収集するマシンで `--json-server` を動かします。

```bash
# 収集するマシンで
tcping --json-server 0.0.0.0 8000 > events.jsonl

# プローブするマシンで
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

コレクターが落ちているか 5xx/429 を返した場合も、tcping はプローブを続け、デフォルトで最大 `10,000` 件の未送信イベントを保持します（`--max-unsent` で変えられます）。

### メトリクス（OTLP と InfluxDB）

プローブと定期的な統計情報を、メトリクスとして Prometheus、Grafana Alloy、OpenTelemetry Collector、InfluxDB に送れます。

```bash
# OTLP で Prometheus へ（--web.enable-otlp-receiver を付けて起動）
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP で Alloy / OpenTelemetry Collector へ（認証ヘッダーは任意）
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 または v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

各マシンは `source` ラベルで自分の名前を伝えます（デフォルトはホスト名。`--source-label` で変えられます）。すべてのメトリクス名、クエリ、すぐに動かせる Grafana の環境は [docs/observability](../observability/README.md) にあります。

---

## フラグ

フラグはターゲットの前でも後ろでも置けます。ハイフンは 1 つでも 2 つでも構いません（`-c 5` と `--c 5` は同じです）。ヘルプの全文は `tcping -h` で見られます。

### プローブ

| フラグ          | デフォルト           | 説明                                                                    |
| --------------- | -------------------- | ----------------------------------------------------------------------- |
| `-c <n>`        | 無制限               | `<n>` 回プローブしたら停止                                              |
| `-i <seconds>`  | `1`                  | プローブの間隔（小数も使えます。例: `0.5`）                             |
| `-t <seconds>`  | `1`（HTTP/S は `3`） | プローブごとのタイムアウト（`0` は無制限）                              |
| `-4`            |                      | IPv4 を強制する                                                         |
| `-6`            |                      | IPv6 を強制する                                                         |
| `-I <name\|IP>` |                      | プローブと DNS に使う送信元インターフェースの名前または IP アドレス     |
| `--proxy <URL>` |                      | TCP と HTTP(S) 用のプロキシ URL（`http`、`https`、`socks5`、`socks5h`） |

> [!TIP]
> `-4` も `-6` も指定しない場合、tcping は到達できるアドレスファミリーを自動で選びます。`-I` を指定した場合は、そのインターフェースのアドレスファミリーが優先されます。

### 名前解決

| フラグ                    | デフォルト           | 説明                                                               |
| ------------------------- | -------------------- | ------------------------------------------------------------------ |
| `-r <n>`                  | なし                 | `<n>` 回続けて失敗したら、ホスト名を再解決する                     |
| `--resolve-every-probe`   |                      | プローブのたびにホスト名を解決する（`-r` より優先）                |
| `--dns-server <IP>`       | システムのデフォルト | カスタムの DNS サーバー（`IP`、`IP:port` または `[IPv6]:port`）    |
| `--dns-timeout <seconds>` | `2`                  | DNS の問い合わせのタイムアウト（`0` は無制限）                     |

### HTTP(S)

| フラグ         | デフォルト | 説明                                                                                   |
| -------------- | ---------- | -------------------------------------------------------------------------------------- |
| `--insecure`   |            | `https://` のターゲットとプロキシの TLS 証明書を検証しない                             |
| `--full-page`  |            | HTTP(S) レスポンスの本文全体をダウンロードする（ページが参照するファイルは取得しない） |

### ターミナル出力

| フラグ                  | デフォルト | 説明                                                           |
| ----------------------- | ---------- | -------------------------------------------------------------- |
| `-v`                    |            | HTTP(S)（TLS、時間）と UDP（プローブの番号）の詳細を表示する   |
| `-D`                    |            | プローブごとにタイムスタンプを表示する                         |
| `--show-source-address` |            | 各プローブに使った送信元の IP とポートを表示する               |
| `--failures-only`       |            | 失敗したプローブだけを表示する（成功したプローブも数には入る） |
| `--no-stats`            |            | 終了時に統計情報を表示しない（`Enter` を押せば表示される）     |
| `--no-color`            |            | カラー出力を無効にする                                         |

### ファイルと JSON の出力

| フラグ               | デフォルト | 説明                                                                     |
| -------------------- | ---------- | ------------------------------------------------------------------------ |
| `-j`                 |            | JSON で出力する                                                          |
| `--pretty`           |            | JSON を整形する（`-j` または `--json-url` が必要）                       |
| `--json-url <URL>`   |            | JSON のイベントを 1 つずつ HTTP サーバーへ `POST` する                   |
| `--csv <file>`       |            | プローブを CSV に保存する（統計情報のファイルには `_stats` が付く）      |
| `--csv-no-timestamp` |            | `--csv` のファイル名に日付や時刻の接尾辞を付けない                       |
| `--sqlite <file>`    |            | 出力を sqlite3 データベースに保存する（Windows では使えない）            |

### メトリクス

| フラグ                       | デフォルト | 説明                                                                                       |
| ---------------------------- | ---------- | ------------------------------------------------------------------------------------------ |
| `--otlp <URL>`               |            | メトリクスを OTLP HTTP エンドポイントへ送る                                                |
| `--otlp-header <header>`     |            | 追加の OTLP ヘッダー。`"Name: value"` の形式（または `OTLP_HEADER` を設定）                |
| `--influxdb <URL>`           |            | メトリクスを InfluxDB v2 または v3 のサーバーへ書き込む                                    |
| `--influxdb-org <org>`       |            | InfluxDB の organization（`--influxdb` を使うときは必須）                                  |
| `--influxdb-bucket <bucket>` |            | InfluxDB の bucket（`--influxdb` を使うときは必須）                                        |
| `--influxdb-token <token>`   |            | InfluxDB の API トークン（`--influxdb` を使うときは必須。`INFLUXDB_TOKEN` でも設定できる） |
| `--stats-interval <seconds>` | `10`       | OTLP や InfluxDB へ統計情報を送る頻度                                                      |
| `--send-interval <seconds>`  | `5`        | OTLP や InfluxDB へ送るまでの最長の待ち時間。バッチが埋まれば、その時点で送る              |
| `--max-unsent <n>`           | `10000`    | 送り先のサーバーが落ちている間に保持する結果の最大数（`--json-url`/OTLP/Influx）           |
| `--source-label <name>`      | ホスト名   | JSON イベントと送信するメトリクスに付けるマシン名                                          |

> [!NOTE]
> - 統計はプローブと一緒に送信されるため、`-i` が長いと遅れます。
> - `--max-unsent` は結果 `10,000` 件につき最大で約 5 MB のメモリを使います。より長い停止に備えるには大きくしてください。そうしないと、古い結果から捨てられることがあります。

### 待ち受け

| フラグ          | デフォルト | 説明                                                                     |
| --------------- | ---------- | ------------------------------------------------------------------------ |
| `--udp-server`  |            | 待ち受けて、UDP データグラムを送信元へ返す（プローブはしない）           |
| `--json-server` |            | 待ち受けて、届いた `--json-url` のイベントを表示する（プローブはしない） |

### 全般

| フラグ                  | デフォルト | 説明                                                            |
| ----------------------- | ---------- | --------------------------------------------------------------- |
| `-h`                    |            | ヘルプを表示して終了                                            |
| `--version`             |            | バージョンを表示して終了                                        |
| `-u`                    |            | アップデートを確認して終了                                      |
| `--completions <shell>` |            | 補完スクリプトを出力する（`bash`、`zsh`、`fish`、`powershell`） |

---

## コントリビュート

プルリクエストとバグ報告を歓迎します！未解決の issue: ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg)

チェックの実行方法、パケットロスや遅延をシミュレートしたテスト、プルリクエストの作り方は [CONTRIBUTING.md](../../CONTRIBUTING.md) を見てください。

## プロジェクトを支援する

tcping が役に立ったら、ほかの人に紹介したり、プロジェクトを支援したりすることを考えてみてください。

- コーヒーをおごる: [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub スポンサー: [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### スポンサー

仕事で tcping を使っていますか？[企業向けティアでスポンサー](https://github.com/sponsors/pouriyajamshidi)になると、ここに会社のロゴを掲載できます。

## ライセンス

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
