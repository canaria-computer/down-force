# down-force 詳細設計書

フィッシング証拠収集CLIツールの詳細設計

## 1. プロジェクト構造

```
down-force/
├── cmd/
│   ├── root.go                 # Cobraルートコマンド
│   ├── lite.go                 # liteモードコマンド
│   ├── init.go                 # 設定ファイル初期化コマンド
│   ├── validate.go             # 設定ファイル検証コマンド
│   └── zip.go                  # レポートZIP化コマンド
├── internal/
│   ├── config/
│   │   ├── config.go           # 設定構造体と読み込み
│   │   ├── template.go         # YAMLテンプレート
│   │   ├── validator.go        # 設定バリデーション
│   │   └── schema.go           # JSONスキーマ定義
│   ├── browser/
│   │   ├── manager.go          # ブラウザセッション管理
│   │   ├── screenshot.go       # スクリーンショット処理
│   │   ├── network.go          # ネットワーク監視
│   │   ├── html_capture.go     # 初期HTML取得
│   │   └── useragent.go        # UA定義
│   ├── analyzer/
│   │   ├── redirect.go         # リダイレクト解析
│   │   ├── dns.go              # DNS/IP解決
│   │   └── har.go              # HAR出力
│   ├── whois/
│   │   ├── whois.go            # WHOIS検索
│   │   ├── rdap.go             # RDAP検索
│   │   └── abuse.go            # Abuse先抽出
│   ├── reporter/
│   │   ├── report.go           # Report.md生成
│   │   ├── summary.go          # Summary.md生成
│   │   ├── xarf_v1.go          # XARF v1生成
│   │   ├── xarf_v3.go          # XARF v3生成
│   │   └── templates.go        # レポートテンプレート
│   └── utils/
│       ├── base32.go           # BASE32エンコード
│       ├── image.go            # 画像処理
│       ├── access_info.go      # アクセス情報自動取得
│       └── zip.go              # ZIP化
├── pkg/
│   └── models/
│       ├── evidence.go         # 証拠データ構造
│       ├── network.go          # ネットワークデータ
│       ├── whois.go            # WHOISデータ
│       └── xarf.go             # XARFデータ
├── schema/
│   └── evidence.schema.json    # evidence.yaml用JSONスキーマ
├── .goreleaser.yaml
├── go.mod
├── go.sum
├── main.go
├── LICENSE
└── README.md
```

## 2. データ構造設計

### 2.1 設定ファイル (evidence.yaml)

```yaml
# evidence.yaml
version: "1.0"
report_id: "151726"  # オプショナル: 既存のケースIDがある場合

target:
  url: "https://phishing.example.com"
  brand: "Example Bank"
  legitimate_url: "https://bank.example.com/login"
  legitimate_domain: "bank.example.com"

user_agents:
  - name: "Desktop_Chrome"
    # user_agent_stringが省略された場合、組み込みのものを使用
    # 初回実行時に実際に使用したUA文字列が自動追加される

  - name: "Mobile_Safari"
    user_agent_string: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_2 like Mac OS X) AppleWebKit/605.1.15"

  - name: "Custom_Browser"
    user_agent_string: "CustomBot/1.0"
    viewport_width: 1280
    viewport_height: 720

notes: |
  Additional information about this phishing case.
```

**設計原則:**
1. `user_agents.name` はディレクトリ名として使用されるため、ファイルシステムで有効な文字のみ許可（アルファベット、数字、アンダースコア、ハイフン）
2. `user_agent_string` が省略され、かつ `name` が組み込みUA名の場合、自動的に標準UAを使用
3. 初回実行時に `user_agent_string` が自動追加され、べき等性を確保
4. `user_agents` リストに含まれるUAのみを実行

### 2.2 アプリケーション設定 (~/.config/down-force/config.yaml)

```yaml
# アプリケーション全体設定（プログラム動作制御）
browser:
  headless: true
  disable_images: false
  disable_javascript: false
  page_load_timeout: 120      # 秒
  idle_timeout: 10            # 秒
  max_redirects: 20
  follow_iframes: true

network:
  timeout: 30
  retry: 3

output:
  default_directory: "./reports"
  compression_level: 9
  screenshot_quality: 90

rdap:
  bootstrap_url: "https://data.iana.org/rdap/"
  cache_ttl: 3600

xarf:
  reporter_org: "Your Organization"
  reporter_org_domain: "example.com"
  reporter_org_email: "reports@example.com"
  reporter_contact_email: "contact@example.com"
  reporter_contact_name: "Your Name"
  reporter_contact_phone: "+1 000 1234567"
  disclosure: true

parallelism:
  max_concurrent_browsers: 6  # 同時実行UA数
```

### 2.3 JSONスキーマ (schema/evidence.schema.json)

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "$id": "https://github.com/your-org/down-force/schema/evidence.schema.json",
  "title": "Evidence Configuration",
  "description": "Configuration file for phishing evidence collection",
  "type": "object",
  "required": ["version", "target", "user_agents"],
  "properties": {
    "version": {
      "type": "string",
      "pattern": "^\\d+\\.\\d+$",
      "description": "Schema version"
    },
    "report_id": {
      "type": "string",
      "description": "Optional case ID for tracking"
    },
    "target": {
      "type": "object",
      "required": ["url", "brand", "legitimate_domain"],
      "properties": {
        "url": {
          "type": "string",
          "format": "uri",
          "description": "Phishing URL to investigate"
        },
        "brand": {
          "type": "string",
          "minLength": 1,
          "description": "Brand being impersonated"
        },
        "legitimate_url": {
          "type": "string",
          "format": "uri",
          "description": "Official website URL"
        },
        "legitimate_domain": {
          "type": "string",
          "pattern": "^[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$",
          "description": "Official domain name"
        }
      }
    },
    "user_agents": {
      "type": "array",
      "minItems": 1,
      "items": {
        "type": "object",
        "required": ["name"],
        "properties": {
          "name": {
            "type": "string",
            "pattern": "^[A-Za-z0-9_-]+$",
            "description": "User agent name (valid as directory name)"
          },
          "user_agent_string": {
            "type": "string",
            "description": "Custom user agent string"
          },
          "viewport_width": {
            "type": "integer",
            "minimum": 320,
            "maximum": 7680
          },
          "viewport_height": {
            "type": "integer",
            "minimum": 240,
            "maximum": 4320
          }
        }
      }
    },
    "notes": {
      "type": "string",
      "description": "Additional notes about the case"
    }
  }
}
```

### 2.4 組み込みUser Agent定義

```go
// internal/browser/useragent.go
type UserAgentProfile struct {
    Name             string
    UserAgentString  string
    ViewportWidth    int
    ViewportHeight   int
    Mobile           bool
    TouchSupport     bool
}

// 組み込みUA（user_agent_stringが省略可能）
var BuiltinUserAgents = map[string]UserAgentProfile{
    "Desktop_Chrome": {
        Name:            "Desktop_Chrome",
        UserAgentString: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
        ViewportWidth:   1920,
        ViewportHeight:  1080,
        Mobile:          false,
    },
    "Desktop_Firefox": {
        Name:            "Desktop_Firefox",
        UserAgentString: "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0",
        ViewportWidth:   1920,
        ViewportHeight:  1080,
        Mobile:          false,
    },
    "Mobile_Safari": {
        Name:            "Mobile_Safari",
        UserAgentString: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1",
        ViewportWidth:   390,
        ViewportHeight:  844,
        Mobile:          true,
        TouchSupport:    true,
    },
    "Mobile_Chrome": {
        Name:            "Mobile_Chrome",
        UserAgentString: "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.6778.135 Mobile Safari/537.36",
        ViewportWidth:   412,
        ViewportHeight:  915,
        Mobile:          true,
        TouchSupport:    true,
    },
    "Android_Webview_Google": {
        Name:            "Android_Webview_Google",
        UserAgentString: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.6778.135 Mobile Safari/537.36",
        ViewportWidth:   412,
        ViewportHeight:  915,
        Mobile:          true,
        TouchSupport:    true,
    },
    "Android_Webview_LINE": {
        Name:            "Android_Webview_LINE",
        UserAgentString: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.6778.135 Mobile Safari/537.36 Line/14.0.1",
        ViewportWidth:   412,
        ViewportHeight:  915,
        Mobile:          true,
        TouchSupport:    true,
    },
}
```

### 2.5 証拠データ構造

```go
// pkg/models/evidence.go
type Target struct {
    URL              string `json:"url"`
    Brand            string `json:"brand"`
    LegitimateURL    string `json:"legitimate_url"`
    Legitimateodomain string `json:"legitimate_domain"`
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

// XARF v3
type XARFv3 struct {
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
├── xarf_v3.json                  # XARF v3形式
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

### 4.1 メインコマンド（シンプル化）

```bash
# 基本実行（設定ファイル必須）
down-force lite -c evidence.yaml

# オプション（プログラム動作制御のみ）
--config, -c          # 設定ファイルパス（必須）
--output, -o          # 出力ディレクトリ（デフォルト: ./reports）
--parallel, -p        # 並列実行数（デフォルト: 6）
--no-screenshot       # スクリーンショット無効
--no-har              # HAR出力無効
--no-html             # HTML取得無効
--no-whois            # WHOIS検索無効
--timeout             # 全体タイムアウト(秒)
--verbose, -v         # 詳細ログ
--dry-run             # 実行内容の確認のみ
```

**設計原則:**
- URL、ブランド名などのコンテンツ情報はすべて `evidence.yaml` で指定
- CLI引数は「プログラムの動作制御」のみ（並列数、タイムアウトなど）
- Docker Composeのようなシンプルさを追求

### 4.2 初期化コマンド

```bash
# テンプレート生成（デフォルトUA付き）
down-force init [filename]

# インタラクティブ生成
down-force init --interactive

# 最小テンプレート（UA 1つのみ）
down-force init --minimal

# 標準出力
down-force init --stdout
```

### 4.3 検証コマンド

```bash
# 設定ファイル検証（JSONスキーマ使用）
down-force validate <config-file>

# 詳細検証（UA名の重複チェックなど）
down-force validate <config-file> --strict
```

### 4.4 補完コマンド

```bash
# evidence.yamlにUA文字列を自動追加（べき等性確保）
down-force complete <config-file>

# 出力例: user_agent_stringが自動追加される
```

## 5. 処理フロー

### 5.1 メイン処理フロー（改訂版）

```
1. 設定ファイル読み込み・JSONスキーマ検証
   ↓
2. UA設定の補完処理（組み込みUA名の場合）
   ↓
3. evidence.yamlへのUA文字列追記（べき等性確保）
   ↓
4. アクセス情報の自動取得
   - 送信元IPv4/IPv6取得
   - GeoIP情報取得
   - ASN/ISP情報取得
   ↓
5. レポートディレクトリ作成（BASE32タイムスタンプ）
   ↓
6. 並行処理開始（並列数制御あり）
   ├─ UA1: ブラウザセッション
   │   ├─ ネットワーク監視開始
   │   ├─ 初期HTML取得（最初のレスポンス）
   │   ├─ ページ読み込み継続
   │   ├─ 待機（idle 10秒 or タイムアウト120秒）
   │   ├─ スクリーンショット撮影
   │   ├─ HAR出力
   │   └─ セッション終了
   ├─ UA2: (同上)
   └─ UA6: (同上)
   ↓
7. 全UAの処理完了待機
   ↓
8. リダイレクトチェーン解析（全HAR統合）
   ↓
9. DNS/IP解決
   ↓
10. WHOIS/RDAP検索（並行）
    ├─ ドメインWHOIS
    ├─ ドメインRDAP
    ├─ IP WHOIS
    ├─ IP RDAP
    └─ IPv6 RDAP（該当時）
    ↓
11. Abuse連絡先抽出
    ↓
12. レポート生成
    ├─ evidence.json
    ├─ access_info.json
    ├─ Report.md（report_id含む）
    ├─ Summary.md（report_id含む）
    ├─ xarf_v1.json
    └─ xarf_v3.json
    ↓
13. 完了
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

```go
// internal/utils/access_info.go

type AccessInfo struct {
    FromIPv4     string    `json:"from_ipv4"`
    FromIPv6     string    `json:"from_ipv6,omitempty"`
    Location     string    `json:"location,omitempty"`
    Country      string    `json:"country"`
    City         string    `json:"city,omitempty"`
    ASN          string    `json:"asn,omitempty"`
    ISP          string    `json:"isp,omitempty"`
    Timestamp    time.Time `json:"timestamp"`
}

func GetAccessInfo() (*AccessInfo, error) {
    // 1. IPv4取得
    ipv4, _ := getPublicIPv4() // api.ipify.org など

    // 2. IPv6取得（利用可能な場合）
    ipv6, _ := getPublicIPv6() // api64.ipify.org など

    // 3. GeoIP情報取得
    geoInfo, _ := getGeoIPInfo(ipv4) // ipapi.co など

    return &AccessInfo{
        FromIPv4:  ipv4,
        FromIPv6:  ipv6,
        Location:  geoInfo.City + ", " + geoInfo.Country,
        Country:   geoInfo.Country,
        City:      geoInfo.City,
        ASN:       geoInfo.ASN,
        ISP:       geoInfo.ISP,
        Timestamp: time.Now(),
    }, nil
}
```

## 6. Report.md テンプレート

```markdown
# Phishing Report

**Report ID:** ${REPORT_ID}
**Generated:** ${GENERATED_AT}
**Tool Version:** down-force ${VERSION}

---

## Takedown Request

Dear Abuse Team,

I am reporting a phishing site that is impersonating  [${BRAND}] (${LEGITIMATE_URL}) in an attempt to steal credentials.
Could you please review this case and take appropriate action?

## Target Information

- **Impersonated Brand:** ${BRAND}
- **Legitimate Domain:** ${LEGITIMATE_DOMAIN}
- **Legitimate URL:** ${LEGITIMATE_URL}
- **Phishing URL:** ${PHISHING_URL}

## Access Details

- **Access From IPv4:** ${ACCESS_IPV4}
- **Access From IPv6:** ${ACCESS_IPV6} (if available)
- **Location:** ${ACCESS_LOCATION}
- **ASN / ISP:** ${ACCESS_ASN} / ${ACCESS_ISP}
- **Timestamp:** ${ACCESS_TIMESTAMP}
- **User Agents Tested:** ${UA_COUNT} different browsers

## Phishing Site Infrastructure

### IP Addresses
- **IPv4:** ${PHISHING_IPV4}
- **IPv6:** ${PHISHING_IPV6} (if resolved)

### Hosting Information
- **ASN:** ${HOSTING_ASN}
- **ISP:** ${HOSTING_ISP}
- **Country:** ${HOSTING_COUNTRY}

## Redirect Chain

${REDIRECT_CHAIN_DETAILS}

## Evidence

- **Screenshots:** ${SCREENSHOT_COUNT} files captured
- **HAR Files:** ${HAR_COUNT} network traces available
- **Initial HTML:** ${HTML_COUNT} source files preserved

All evidence files are included in this report package.

## Abuse Contacts

${ABUSE_CONTACTS_LIST}

---

**Note:**
Report ID: ${REPORT_ID}
```

## 7. Summary.md テンプレート

```markdown
# Phishing Report Summary

**ID:** ${REPORT_ID} | **Date:** ${DATE}

## Request
Immediate takedown of phishing site impersonating ${BRAND}

## Target
- **Phish:** ${PHISHING_URL}
- **Legit:** ${LEGITIMATE_DOMAIN}

## Access
- **From:** ${ACCESS_IPV4} (${ACCESS_LOCATION})
- **When:** ${TIMESTAMP}
- **UA:** ${UA_COUNT} tested

## Infrastructure
- **IP:** ${PHISHING_IPV4}
- **ISP:** ${HOSTING_ISP}
- **ASN:** ${HOSTING_ASN}

## Redirects
${FIRST_URL} → ... → ${FINAL_URL}
(${REDIRECT_COUNT} hops)

## Evidence
${SCREENSHOT_COUNT} screenshots, ${HAR_COUNT} HARs included

## Contacts
${ABUSE_EMAILS}
```

## 8. べき等性の実装

```go
// internal/config/config.go

// evidence.yamlを読み込み、不足しているUA文字列を補完
func LoadAndCompleteConfig(path string) (*EvidenceConfig, error) {
    cfg, err := loadConfig(path)
    if err != nil {
        return nil, err
    }

    modified := false
    for i := range cfg.UserAgents {
        ua := &cfg.UserAgents[i]

        // user_agent_stringが空で、かつ組み込みUA名の場合
        if ua.UserAgentString == "" {
            if builtinUA, ok := BuiltinUserAgents[ua.Name]; ok {
                ua.UserAgentString = builtinUA.UserAgentString
                if ua.ViewportWidth == 0 {
                    ua.ViewportWidth = builtinUA.ViewportWidth
                }
                if ua.ViewportHeight == 0 {
                    ua.ViewportHeight = builtinUA.ViewportHeight
                }
                modified = true
            }
        }
    }

    // 補完した場合、ファイルを更新
    if modified {
        if err := saveConfig(path, cfg); err != nil {
            return nil, err
        }
    }

    return cfg, nil
}
```

## 9. XARF生成ロジック

```go
// internal/reporter/xarf_v1.go

func GenerateXARFv1(evidence *Evidence, config *Config) (*XARFv1, error) {
    xarf := &XARFv1{
        Disclosure: config.XARF.Disclosure,
        Version:    "1",
    }

    // OnBehalfOf: 正規サイト情報
    xarf.OnBehalfOf = &OnBehalfOf{
        ComplainantOrg:       evidence.Target.Brand,
        ComplainantOrgDomain: evidence.Target.LegitimateaDomain,
    }

    // ReporterInfo: 設定ファイルに情報がある場合のみ
if config.XARF.ReporterOrg != "" {
        xarf.ReporterInfo = &ReporterInfoV1{
            ReporterOrg:       config.XARF.ReporterOrg,
            ReporterOrgDomain: config.XARF.ReporterOrgDomain,
        }
    }

    // Report
    xarf.Report = ReportV1{
        SourceUrl:      evidence.Target.URL,
        ReportClass:    "Content",
        ReportType:     "Phishing",
        SourceIp:       evidence.Network.IPv4Addresses[0].IP,
        ReporterCaseID: evidence.Metadata.ReportID,
        Date:           evidence.Metadata.GeneratedAt.Format(time.RFC3339),
    }

    return xarf, nil
}

// internal/reporter/xarf_v3.go

func GenerateXARFv3(evidence *Evidence, config *Config) (*XARFv3, error) {
    xarf := &XARFv3{
        Version:    "3",
        Disclosure: config.XARF.Disclosure,
    }

    // ReporterInfo: 設定ファイルに情報がある場合のみ
    if config.XARF.ReporterOrg != "" {
        xarf.ReporterInfo = &ReporterInfoV3{
            ReporterOrg:          config.XARF.ReporterOrg,
            ReporterOrgDomain:    config.XARF.ReporterOrgDomain,
            ReporterOrgEmail:     config.XARF.ReporterOrgEmail,
            ReporterContactEmail: config.XARF.ReporterContactEmail,
            ReporterContactName:  config.XARF.ReporterContactName,
            ReporterContactPhone: config.XARF.ReporterContactPhone,
        }
    }

    // Report
    xarf.Report = ReportV3{
        ReportClass:    "Content",
        ReportType:     "Phishing",
        Date:           evidence.Metadata.GeneratedAt.Format(time.RFC3339),
        ReporterCaseID: evidence.Metadata.ReportID,
        SourceIp:       evidence.Network.IPv4Addresses[0].IP,
        SourceUrl:      evidence.Target.URL,
        Ongoing:        true,
    }

    // Samples: 初期HTMLを含める（オプショナル）
    if len(evidence.HTMLCaptures) > 0 {
        firstHTML := evidence.HTMLCaptures[0]
        htmlContent, _ := ioutil.ReadFile(firstHTML.Filename)

        xarf.Report.Samples = []Sample{
            {
                ContentType:   "text/html",
                Base64Encoded: false,
                Description:   "Initial HTML response",
                Payload:       string(htmlContent),
            },
        }
    }

    return xarf, nil
}
```

## 10. 環境変数サポート

```bash
# ~/.config/down-force/config.yaml の代わりに環境変数で設定可能

# ブラウザ設定
export DOWNFORCE_HEADLESS=true
export DOWNFORCE_PAGE_TIMEOUT=120
export DOWNFORCE_IDLE_TIMEOUT=10

# 出力設定
export DOWNFORCE_OUTPUT_DIR=./reports
export DOWNFORCE_SCREENSHOT_QUALITY=90

# XARF設定
export DOWNFORCE_XARF_REPORTER_ORG="Your Org"
export DOWNFORCE_XARF_REPORTER_DOMAIN="example.com"
export DOWNFORCE_XARF_REPORTER_EMAIL="reports@example.com"

# 並列処理
export DOWNFORCE_MAX_PARALLEL=6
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

## 12. コンパイル

`go build -ldflags '-X github.com/canaria-computer/down-force/cmd.version=0.0.0' main.go`