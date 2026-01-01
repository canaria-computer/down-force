# down-force 詳細設計書

フィッシング証拠収集CLIツールの詳細設計

## 1. プロジェクト目的

<!-- Todo -->

## 2. データ構造設計

### 2.1 設定ファイル (evidence.yaml)

```yaml
# evidence.yaml
version: "1.0"
target:
  url: "https://phishing.example.com"
  brand: "Example Bank"
  legitimate_url: "https://bank.example.com/login"
  legitimate_domain: "bank.example.com"

user_agents:
  - name: "Desktop_Chrome"
    # user_agent_stringが省略された場合、組み込みのものを使用
    # 初回実行時に実際に使用したUA文字列が自動追加される

  - name: "iPhone 14"
    # プリセットデバイス名（完全一致）を指定すると、該当デバイスの全設定を自動適用
    # user_agent_string, screen, accept_language, capabilities が自動補完される

  - name: "Mobile_Safari"
    user_agent_string: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_2 like Mac OS X) AppleWebKit/605.1.15"
    accept_language: "ja-JP,ja;q=0.9"
    capabilities:
      - touch
      - mobile
    screen:
      device_pixel_ratio: 3.0
      vertical:
        width: 390
        height: 844
      horizontal:
        width: 844
        height: 390

  - name: "Custom_Browser"
    user_agent_string: "CustomBot/1.0"
    screen:
      vertical:
        width: 1280
        height: 720

notes: |
  Additional information about this phishing case.
```

**設計原則:**
1. `user_agents.name` はディレクトリ名として使用されるため、ファイルシステムで有効な文字のみ許可（アルファベット、数字、アンダースコア、ハイフン）
2. `user_agents.name` がプリセットデバイス名と完全一致する場合、対応するデバイスの全設定を自動適用
3. `user_agent_string` が省略され、かつ `name` がプリセット名の場合、自動的に標準設定を使用
4. `screen`, `accept_language`, `capabilities` が省略され、かつ `name` がプリセット名の場合、自動的に標準設定を適用
5. 初回実行時に不足していた情報が自動追加され、べき等性を確保
6. `user_agents` リストに含まれるUAのみを実行

### 2.2 アプリケーション設定 (~/.config/down-force/config.yaml)

[参照](doc/app-behavior-config.md)

### 2.3 JSONスキーマ

`schema/evidence.schema.json` でdevices.Device型と互換性のあるスキーマを定義

### 2.4 組み込みUser Agent定義とデバイスプリセット

`internal/customdevices/devices.go` にプリセットデバイスプロファイルが定義されています。

**プリセットデバイス一覧:**

対応デバイスを確認するには以下のコマンドを使用します。
```bash
down-force devices                  # 全デバイス表示
down-force devices --name iphone    # iPhone系デバイスを検索
```

**デバイス補完の例:**

`evidence.yaml` で以下のように指定した場合:
```yaml
user_agents:
  - name: "iPhone 14"
```

実行後、以下のように自動補完されます:
```yaml
user_agents:
  - name: "iPhone 14"
    user_agent_string: "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/99.0.4844.47 Mobile/15E148 Safari/604.1"
    accept_language: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7"
    capabilities:
      - touch
      - mobile
    screen:
      device_pixel_ratio: 3.0
      horizontal:
        width: 844
        height: 390
      vertical:
        width: 390
        height: 844
```

### 2.5 証拠データ構造

```go
// pkg/models/evidence.go
type Target struct {
    URL              string `json:"url"`
    Brand            string `json:"brand"`
    LegitimateURL    string `json:"legitimate_url"`
    LegitimateDomain string `json:"legitimate_domain"`
}

type NetworkEvidence struct {
    IPv4Addresses []IPInfo `json:"ipv4_addresses"`
    IPv6Addresses []IPInfo `json:"ipv6_addresses"`
    HARFile       string   `json:"har_file"`
}

type IPInfo struct {
    IP       string    `json:"ip"`
    Hostname string    `json:"hostname,omitempty"`
    ASN      string    `json:"asn,omitempty"`
    Country  string    `json:"country,omitempty"`
    ISP      string    `json:"isp,omitempty"`
    ResolvedAt time.Time `json:"resolved_at"`
}

type Screenshot struct {
    UserAgent   string    `json:"user_agent"`
    Filename    string    `json:"filename"`
    URL         string    `json:"url"`
    CapturedAt  time.Time `json:"captured_at"`
    Width       int       `json:"width"`
    Height      int       `json:"height"`
    Success     bool      `json:"success"`
    Error       string    `json:"error,omitempty"`
}

type RedirectHop struct {
    Index       int       `json:"index"`
    URL         string    `json:"url"`
    Method      string    `json:"method"` // "http", "meta", "javascript"
    StatusCode  int       `json:"status_code,omitempty"`
    Timestamp   time.Time `json:"timestamp"`
}

type WHOISData struct {
    DomainWHOIS string          `json:"domain_whois_file"`
    IPWHOIS     string          `json:"ip_whois_file"`
    DomainRDAP  string          `json:"domain_rdap_file"`
    IPRDAP      string          `json:"ip_rdap_file"`
    IPv6RDAP    string          `json:"ipv6_rdap_file,omitempty"`
    AbuseEmails []AbuseContact  `json:"abuse_contacts"`
}

type AbuseContact struct {
    Email       string `json:"email"`
    Source      string `json:"source"` // "domain", "ip", "ipv6"
    Description string `json:"description,omitempty"`
}

type Evidence struct {
    Metadata      Metadata          `json:"metadata"`
    Target        Target            `json:"target"`
    Access        AccessInfo        `json:"access"`
    Network       NetworkEvidence   `json:"network"`
    DNS           DNSEvidence       `json:"dns"`
    Screenshots   []Screenshot      `json:"screenshots"`
    HTMLCaptures  []HTMLCapture     `json:"html_captures"`
    WHOIS         WHOISData         `json:"whois"`
    RedirectChain []RedirectHop     `json:"redirect_chain"`
}

type Metadata struct {
    Version      string    `json:"version"`
    GeneratedAt  time.Time `json:"generated_at"`
    ToolVersion  string    `json:"tool_version"`
    ReportID     string    `json:"report_id"`
    ConfigFile   string    `json:"config_file"`
}

type AccessInfo struct {
    FromIPv4     string    `json:"from_ipv4"`
    FromIPv6     string    `json:"from_ipv6,omitempty"`
    Location     string    `json:"location,omitempty"`
    ASN          string    `json:"asn,omitempty"`
    ISP          string    `json:"isp,omitempty"`
    Timestamp    time.Time `json:"timestamp"`
}

type HTMLCapture struct {
    UserAgent    string    `json:"user_agent"`
    Filename     string    `json:"filename"`
    URL          string    `json:"url"`
    CapturedAt   time.Time `json:"captured_at"`
    Size         int64     `json:"size"`
    ContentType  string    `json:"content_type"`
    StatusCode   int       `json:"status_code"`
}
```

### 2.6 XARF データ構造

```go
// pkg/models/xarf.go

// XARF v1
type XARFv1 struct {
    Disclosure  bool              `json:"Disclosure"`
    Version     string            `json:"Version"`
    OnBehalfOf  *OnBehalfOf       `json:"OnBehalfOf,omitempty"`
    ReporterInfo *ReporterInfoV1  `json:"ReporterInfo,omitempty"`
    Report      ReportV1          `json:"Report"`
}

type OnBehalfOf struct {
    ComplainantOrg       string `json:"ComplainantOrg"`
    ComplainantOrgDomain string `json:"ComplainantOrgDomain"`
}

type ReporterInfoV1 struct {
    ReporterOrgDomain string `json:"ReporterOrgDomain"`
    ReporterOrg       string `json:"ReporterOrg"`
}

type ReportV1 struct {
    SourceUrl      string `json:"SourceUrl"`
    ReportClass    string `json:"ReportClass"`
    ReportType     string `json:"ReportType"`
    SourceIp       string `json:"SourceIp"`
    ReporterCaseID string `json:"ReporterCaseID"`
    Date           string `json:"Date"`
}

// XARF v3 is old version
/* type XARFv3 struct {
    Version      string          `json:"Version"`
    ReporterInfo *ReporterInfoV3 `json:"ReporterInfo,omitempty"`
    Disclosure   bool            `json:"Disclosure"`
    Report       ReportV3        `json:"Report"`
}

type ReporterInfoV3 struct {
    ReporterOrg          string `json:"ReporterOrg"`
    ReporterOrgDomain    string `json:"ReporterOrgDomain"`
    ReporterOrgEmail     string `json:"ReporterOrgEmail"`
    ReporterContactEmail string `json:"ReporterContactEmail"`
    ReporterContactName  string `json:"ReporterContactName"`
    ReporterContactPhone string `json:"ReporterContactPhone"`
}

type ReportV3 struct {
    ReportClass     string    `json:"ReportClass"`
    ReportType      string    `json:"ReportType"`
    Date            string    `json:"Date"`
    ReporterCaseID  string    `json:"ReporterCaseID"`
    SourceIp        string    `json:"SourceIp"`
    SourcePort      int       `json:"SourcePort,omitempty"`
    SourceUrl       string    `json:"SourceUrl"`
    Ongoing         bool      `json:"Ongoing"`
    Samples         []Sample  `json:"Samples,omitempty"`
}

type Sample struct {
    ContentType   string `json:"ContentType"`
    Base64Encoded bool   `json:"Base64Encoded"`
    Description   string `json:"Description"`
    Payload       string `json:"Payload"`
}
*/
```

## 3. 出力ディレクトリ構造

```
report-GE3TMNJQGY3DOOJZBI/
├── evidence.yaml                 # 検証設定ファイル(UA文字列が自動追加済み)
├── evidence.json                 # 機械可読形式の証拠データ
├── access_info.json              # アクセス情報（自動取得）
├── Report.md                     # 詳細レポート（report_id含む）
├── Summary.md                    # 要約レポート（report_id含む）
├── xarf_v1.json                  # XARF v1形式
├── xarf_v4.json                  # XARF v4形式
├── domain_whois.txt
├── ip_whois.txt
├── domain_rdap.json
├── ip_rdap.json
├── ipv6_rdap.json               # IPv6対応時のみ
├── Desktop_Chrome/
│   ├── screenshot.png
│   ├── traffic.har
│   └── initial.html             # 初期読み込みHTML
├── Desktop_Firefox/
│   ├── screenshot.png
│   ├── traffic.har
│   └── initial.html
├── Mobile_Safari/
│   ├── screenshot.png
│   ├── traffic.har
│   └── initial.html
├── Mobile_Chrome/
│   ├── screenshot.png
│   ├── traffic.har
│   └── initial.html
├── Android_Webview_Google/
│   ├── screenshot.png
│   ├── traffic.har
│   └── initial.html
└── Android_Webview_LINE/
    ├── screenshot.png
    ├── traffic.har
    └── initial.html
```

## 4. CLI コマンド設計

### 4.1 メインコマンド（lite）

`lite` コマンドは、シンプルかつ迅速な証拠収集を行うためのメインコマンドです。

```bash
# 基本実行（設定ファイル必須）
# user_agents.name に基づき、UA文字列が自動的に設定ファイルに追記・保存されます。
down-force lite -c evidence.yaml

# 簡易実行（evidence.yaml, インタラクティブモード）
down-force lite run
# 以下と同等: down-force lite -c evidence.yaml --interactive
```

#### オプション

| オプション      | 短縮 | 説明                                     | デフォルト       |
| :-------------- | :--- | :--------------------------------------- | :--------------- |
| `--config`      | `-c` | 設定ファイルパス                         | `evidence.yaml`  |
| `--interactive` | `-i` | インタラクティブモード（ヘッドフル起動） | `false`          |
| `--browser`     | `-b` | 使用するブラウザ実行ファイルのパス       | 組み込みchromium |
| `--no-complete` |      | 設定ファイルの自動補完・保存を無効化     | `false`          |

**補完と保存の動作:**
デフォルトでは、`evidence.yaml` 内のUser Agent設定でデバイス情報が不足している場合、プリセットデバイスから自動的に補完を行い、**設定ファイルを上書き保存**します。
これにより、収集に使用された正確な情報が設定ファイル内に残り、将来的な再現性（Idempotency）が担保されます。
もし設定ファイルを変更したくない（読み取り専用で使用したい）場合は、`--no-complete` フラグを指定してください。

**`lite run` コマンドの関係:**
`down-force lite run` は、頻繁に利用される「`evidence.yaml` を使用したインタラクティブ実行」へのエイリアスです。
内部的には `down-force lite -c evidence.yaml -i` を呼び出しているのと同等ですが、`--no-complete` は指定できず、常に設定ファイルの補完・保存が行われます。
HTML要素のセレクタ確認や、CAPTCHAの手動突破が必要な場合に便利です。

**`--browser`** オプションは起動するブラウザを指定します。パスを指定することで、組み込みのブラウザではなく、任意のブラウザを使用することができます。

### 4.2 初期化コマンド

✅ **実装済み**: `cmd/init.go`, `internal/config/template.go`

```bash
# テンプレート生成（デフォルトUA付き）
down-force init [filename]

# インタラクティブ生成（huh TUI）
down-force init --interactive

# 最小テンプレート（UA 1つのみ）
down-force init --minimal

# 標準出力
down-force init --stdout
```

生成されるYAMLには `yaml-language-server` スキーマ参照が自動的に含まれます。

### 4.3 検証コマンド

✅ **実装済み**: `cmd/validate.go`, `internal/config/config.go`

```bash
down-force validate <config-file>        # Default: strict mode

down-force validate <config-file> --lax  # Lenient mode (schema only)
```

strict モードでは以下を検証:
- JSON Schema validation
- UA名の重複チェック
- ディレクトリ名として有効なUA名チェック
- 必須フィールドの存在チェック

### 4.4 補完コマンド

✅ **実装済み**: `cmd/complete.go`

```bash
# evidence.yamlにUA文字列を自動追加（べき等性確保）
down-force complete <config-file>

# プレビューのみ（ファイル変更なし）
down-force complete <config-file> --dry-run
```

### 4.5 プリセットデバイス確認コマンド

```bash
down-force devices                  # 全プリセットデバイス表示
down-force devices --name iphone    # ファジー検索でiPhone系デバイス表示
```

各デバイスの詳細情報（User-Agent、Accept-Language、Capabilities、Screen情報）が表示されます。

## 5. 処理フロー

### 5.1 メイン処理フロー（改訂版）

```
1. 設定ファイル読み込み・JSONスキーマ検証
   ├─ プロキシ設定読み込み
   ├─ DNS検証設定読み込み
   ├─ UA設定の補完処理（プリセットデバイス名の場合）
   ├─ evidence.yamlへのUA文字列追記（べき等性確保）
   ├─ アクセス情報の自動取得
   ├─ レポートディレクトリ作成（BASE32タイムスタンプ）
   ↓
2. DNS/IP事前検証（最優先）✅ **実装済み**: `internal/network/dns.go`, `internal/network/reachability.go`
   ├─ DoH並行クエリ（Quad9/Cloudflare/Google）
   ├─ システムDNS解決
   ├─ 結果比較（改ざん検出/応答がいずれかにでもあれば続行）
   ├─ IPv4/IPv6アドレス取得
   └─ DNS解決失敗 → 終了
   ↓
3. WHOIS/RDAP事前確認（早期終了判定）✅ **実装済み**: `cmd/lite.go`, `internal/whois/rdap.go`
   - `lite` コマンド実行時に自動的にチェックされます。
   - **中断**: ドメインステータスが `clientHold`, `serverHold`, `pendingDelete` の場合 (明確に停止している場合)。
   - **続行**: ステータスが `OK` の場合、またはWHOIS/RDAPの取得に失敗した場合 (Fail-open)。
   ├─ ドメインWHOIS (`github.com/likexian/whois`)
   └─ ドメインRDAP (`github.com/openrdap/rdap`)
   ↓
4. アクセス情報の取得/検証
   ├─ プロキシ未使用時
   │   └─ キャッシュ利用（6時間有効）
   └─ プロキシ使用時
       ├─ キャッシュを無視
       ├─ プロキシ経由でアクセス情報取得
       └─ 毎回検証（送信元IPが動的に変わる可能性）
   ↓
5. evidence.yamlへのUA文字列追記（べき等性確保）✅ **実装済み**: `internal/config/config.go`
   ↓
6. レポートディレクトリ作成（BASE32タイムスタンプ）
   ↓
7. 並行処理開始（並列数制御あり + レート制限）
   ├─ UA1: ブラウザセッション（プロキシ経由）
   │   ├─ ブラウザ起動（プロキシ設定適用）
   │   ├─ ネットワーク監視開始
   │   ├─ 初回アクセス
   │   ├─ HTTP Statusコード確認
   │   │   ├─ 200番台 → 続行
   │   │   ├─ 300番台 → リダイレクト追跡
   │   │   ├─ 403（ルートパス） → 終了
   │   │   ├─ 404/410/451 → 終了（既に削除）
   │   │   ├─ 5xx → リトライ後終了
   │   │   ├─ TLS Error → 2回リトライ後終了
   │   │   └─ HTTPS不可 → 終了
   │   ├─ 初期HTML取得（最初のレスポンス）
   │   ├─ ページ読み込み継続
   │   ├─ 待機（idle 10秒 or タイムアウト120秒）
   │   ├─ スクリーンショット撮影
   │   ├─ HAR出力
   │   └─ セッション終了
   ├─ [レート制限待機] 同一オリジンへの連続アクセス防止
   ├─ UA2: (同上)
   └─ UA6: (同上)
   ↓
8. 全UAの処理完了待機
   ↓
9. 各UAのリダイレクトチェーン解析
    └─ それぞれのHARから独立して解析
    ↓
10. レポート生成
    ├─ evidence.json
    ├─ Report.md（report_id含む）
    ├─ Summary.md（report_id含む）
    ├─ xarf_v1.json
    ├─ xarf_v3.json
    ├─ abuse_report_draft_{report_id}.eml
    ↓
11. 完了

1 Email 送信/ 下書きセット
```

### 5.2 初期HTML取得処理

```go
// ページ読み込みとは独立して初期HTMLを保存
func CaptureInitialHTML(page *rod.Page) (string, error) {
    // 最初のHTMLレスポンスを取得
    // 方法1: ネットワークイベントで最初のDocument responseを監視
    // 方法2: page.HTML()で取得（ただしJSが実行される前）

    // タイミング: DOMContentLoadedの前
    // 目的: CSR SPAの場合でも元のHTMLソースを記録

    return htmlContent, nil
}
```

**重要ポイント:**
- スクリーンショットのタイミングとは完全に独立
- 最初のHTTPレスポンスとして受信したHTMLを保存
- React/Vue等のSPAでも元のHTMLが保存される
- リダイレクト解析やHAR分析に活用

### 5.3 アクセス情報自動取得

OK.

## 6. Report.md テンプレート

[参照](doc/Report-template.md)

## 7. Summary.md テンプレート

[参照](doc/Summary-template.md)

## 8. べき等性の実装

✅ **実装済み**: `internal/config/config.go`

## 9. XARF生成ロジック

[参照](doc/Generat-XARF.md)

## 10. 環境変数サポート

[参照](doc/app-behavior-config.md)

## 10. メール統合

### 10.1 基本操作
```bash
down-force email draft -upload # IMAP 下書きボックスにセット
down-force email draft -export # .eml 出力
down-force email draft -preview # プレビュー表示
down-force email send-with-confirm # 確認して送信
down-force email send-with-confirm -no-set-message-id # メッセージIDを設定しない
down-force email draft -plain-text-only # プレーンテキスト出力
```

### メッセージID形式

報告者のメールアドレスのユーザ名を `${SENDER_USERNAME}`、
報告者のメールのドメインを `${SENDER_DOMAIN}`、
ユニーク確保のためのランダム文字列を `${RANDOM}`、
報告IDを `${REPORT_ID}`、として以下のように生成します。

```
<${SENDER_USERNAME}#${REPORT_ID}%${RANDOM}@${SENDER_DOMAIN}>
```

例：報告者のメールアドレスが `predator+XYZ@2pc.nexus` で、報告IDが `1234567890` で、ランダム文字列が `abcdefg` の場合
```plaintext
<predator+XYZ#1234567890%abcdefg@2pc.nexus>
```

## 11. 利用ライブラリ

- github.com/spf13/cobra@latest
- github.com/go-rod/rod@latest
- gopkg.in/yaml.v3@latest
- github.com/xeipuuv/gojsonschema@latest
- github.com/openrdap/rdap@latest
- github.com/disintegration/imaging@latest
- golang.org/x/image@latest
- github.com/charmbracelet/log@latest
- github.com/charmbracelet/huh@latest
- github.com/yuin/goldmark@latest
- github.com/knadh/koanf/v2@latest

## 12. コンパイル

`go build -ldflags '-X github.com/canaria-computer/down-force/cmd.version=0.0.0' main.go`
