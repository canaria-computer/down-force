# CLI 動作制御設定ファイル・環境変数

このドキュメントは、アプリケーションの動作（プロキシ、タイムアウト、報告者情報など）を制御する設定項目を定義します。
これらの設定は `~/.config/down-force/config.yaml`
から読み込まれるか、環境変数でオーバーライド可能です。

※ `evidence.yaml`
は「ターゲット固有の情報」のみを扱い、この設定ファイルは「ツール自体の振る舞い」および「報告者のアイデンティティ」を管理します。

CLIフラグ > 環境変数 > 設定ファイル > デフォルト値 の順に優先されます。

## 1. 設定ファイル構造 (YAML)

```yaml
# ~/.config/down-force/config.yaml

# ブラウザ・クローラ設定
browser:
  headless: true # default: true (lite -i コマンド等はこれを無視してfalseになる場合あり)
  page_load_timeout: 120 # 秒 (ページのロード待機最大時間)
  idle_timeout: 10 # 秒 (ネットワーク活動が静止したとみなす待機時間)
  max_redirects: 20 # リダイレクト追跡の上限数
  disable_images: false # 画像のロードを無効化するか (帯域節約)
  disable_javascript: false # JSを無効化するか (基本はfalse推奨)

  # ビューポート設定 (Headlessモード時のデフォルト)
  viewport:
    width: 1920
    height: 1080

# ネットワーク・プロキシ設定
network:
  timeout: 30 # 秒 (TCP接続/リクエストのタイムアウト)
  retry: 2 # 失敗時のリトライ回数
  proxy_url: "" # 例: "http://user:pass@host:port"
  # 空欄の場合、システム環境変数 (HTTP_PROXY/HTTPS_PROXY) に従う

  # DNS検証 (DoH) 設定
  # 偽装サイトがDNSレベルでブロックされているかなどを検証するために使用
  dns:
    enable_doh: true # DoH (DNS over HTTPS) による解決を行うか
    providers: # 使用するDoHプロバイダ
      - "quad9"
      - "cloudflare"
      - "google"

# 出力・レポート生成設定
output:
  default_directory: "./reports"
  screenshot_quality: 90 # スクリーンショット品質 (JPEG時 / PNGの場合は圧縮率に影響)
  save_html: true # 初期HTML (Initial Response) を保存するか
  save_har: true # HAR (HTTP Archive) を保存するか

  # レポートの表現設定
  report:
    defang_urls: true # URLを無害化して記載する (hxxp://... 形式)

# 報告者情報・XARF設定
# Report.md テンプレートおよび XARF 形式のエクスポートに使用されます
reporter:
  # 組織情報 (XARF: ReporterInfo)
  organization:
    name: "Your Organization"
    domain: "example.com"
    email: "abuse-report@example.com"

  # 連絡先担当者 (XARF: ReporterContact)
  contact:
    name: "Incident Responder"
    email: "contact@example.com"
    phone: "+1 234 567 8900"

  # 同意・開示設定 (Report.md の法的文言/同意フラグ等に反映)
  consent:
    disclosure: true # XARF: Disclosure (情報公開の可否)
    share_with_third_parties: true # 第三者(ホスティング会社等)への共有に同意するか
    identity_to_third_parties: false # 第三者への「報告者身元」の開示に同意するか
    share_with_site_owner: false # 侵害サイト所有者への通知に同意するか
    identity_to_site_owner: false # 侵害サイト所有者への「報告者身元」の開示に同意するか
email:
  # 送信元・返信先メールアドレス（プレースホルダ対応: {report_id} のみ）
  # レポートIDはBase58エンコードされたUNIXタイムスタンプ（例: MjAyNjAxMDgtMTc0NTQ0）
  from: "abuse+{report_id}@example.com" # 送信元メールアドレス
  reply_to: "" # 返信先アドレス（未指定の場合はReply-Toヘッダーをセットしない）

  imap:
    uri: "imap://user%40example.com:password@imap.example.com:993" # 認証情報のみ（プレースホルダ不可、@は%40にエンコード）
    secure: "STARTTLS" # "None", "SSL", "STARTTLS"
    draft_folder: "INBOX.Drafts" # "Auto": RFC 6154 IMAP SPECIAL-USE でセットする。手動も可能
    timeout: 30 # 秒 (IMAP接続タイムアウト、CLIフラグで上書き可能)
  smtp:
    uri: "smtp://user%40example.com:password@smtp.example.com:587" # 認証情報のみ（プレースホルダ不可、@は%40にエンコード）
    secure: "STARTTLS" # "None", "SSL", "STARTTLS"
  mime-type: "text/plain" # "text/plain", "multipart/alternative" (HTMLへの変換は自動的に行います。)

  # セキュリティオプション (開発環境専用、詳細は下記セクション参照)
  security:
    ignore_tls_errors: false # TLS証明書検証をスキップ
    allow_unsafe_html: false # HTMLサニタイゼーションを無効化
```

### Email セキュリティオプション

次の機能は、セキュリティの一部を意図的に無効化するものです。
その危険性を理解している場合のみ有効にしてください。

#### `email.security.ignore_tls_errors`

SMTP/IMAP接続時のTLS/SSL証明書検証をスキップします。
自己署名証明書、証明書が期限切れのテスト用途としての場合に使用します。

#### `email.security.allow_unsafe_html`

Markdownメールに埋め込むHTMLコンテンツのサニタイゼーションを無効化します。
この機能を無効化する場合には、細心の注意を払って送信するメールペイロードを確認してください。
悪意あるコンテンツは、配信された場合あなただけでなく他の第三者にも被害を及ぼす可能性があるほか、
あなたのドメインやメールアドレス、IPアドレスの評判が損なわれる可能性もあります。

````
## 2. 環境変数マッピング

CI/CDパイプラインやコンテナ環境での利用を想定し、すべての設定は環境変数で定義可能です。
環境変数は設定ファイルよりも優先されます。

### ブラウザ制御

| YAMLキー                    | 環境変数                 | デフォルト |
| --------------------------- | ------------------------ | ---------- |
| `browser.headless`          | `DOWNFORCE_HEADLESS`     | `true`     |
| `browser.page_load_timeout` | `DOWNFORCE_PAGE_TIMEOUT` | `120`      |
| `browser.idle_timeout`      | `DOWNFORCE_IDLE_TIMEOUT` | `10`       |

### ネットワーク・プロキシ

| YAMLキー                 | 環境変数                    | デフォルト |
| ------------------------ | --------------------------- | ---------- |
| `network.timeout`        | `DOWNFORCE_NETWORK_TIMEOUT` | `30`       |
| `network.proxy_url`      | `DOWNFORCE_PROXY_URL`       | -          |
| `network.dns.enable_doh` | `DOWNFORCE_DNS_DOH`         | `true`     |

### 出力設定

| YAMLキー                    | 環境変数                | デフォルト  |
| --------------------------- | ----------------------- | ----------- |
| `output.default_directory`  | `DOWNFORCE_OUTPUT_DIR`  | `./reports` |
| `output.report.defang_urls` | `DOWNFORCE_DEFANG_URLS` | `true`      |

### 報告者・同意設定 (Reporter Identity)

これらは `Report.md` 生成時に自動的に埋め込まれます。

| YAMLキー                                     | 環境変数                        | 説明                            |
| -------------------------------------------- | ------------------------------- | ------------------------------- |
| `reporter.organization.name`                 | `DOWNFORCE_REPORTER_ORG`        | 報告元の組織名                  |
| `reporter.organization.email`                | `DOWNFORCE_REPORTER_EMAIL`      | Abuse報告用メールアドレス       |
| `reporter.contact.email`                     | `DOWNFORCE_CONTACT_EMAIL`       | 連絡先メールアドレス            |
| `reporter.consent.share_with_third_parties`  | `DOWNFORCE_CONSENT_SHARE_THIRD` | 第三者共有の同意 (true/false)   |
| `reporter.consent.identity_to_third_parties` | `DOWNFORCE_CONSENT_ID_THIRD`    | 第三者への身元開示 (true/false) |

### Email セキュリティ

| YAMLキー                           | 環境変数                                     | デフォルト     | 説明                                       |
| ---------------------------------- | -------------------------------------------- | -------------- | ------------------------------------------ |
| `email.from`                       | `DOWNFORCE_EMAIL_FROM`                       | -              | 送信元メールアドレス（プレースホルダ対応） |
| `email.reply_to`                   | `DOWNFORCE_EMAIL_REPLY_TO`                   | -              | 返信先メールアドレス（プレースホルダ対応） |
| `email.imap.uri`                   | `DOWNFORCE_EMAIL_IMAP_URI`                   | -              | IMAP接続URI（認証情報のみ）                |
| `email.imap.secure`                | `DOWNFORCE_EMAIL_IMAP_SECURE`                | -              | IMAP暗号化方式                             |
| `email.imap.draft_folder`          | `DOWNFORCE_EMAIL_IMAP_DRAFT_FOLDER`          | `INBOX.Drafts` | IMAP下書きフォルダ                         |
| `email.imap.timeout`               | `DOWNFORCE_EMAIL_IMAP_TIMEOUT`               | `30`           | IMAP接続タイムアウト（秒）                 |
| `email.smtp.uri`                   | `DOWNFORCE_EMAIL_SMTP_URI`                   | -              | SMTP接続URI（認証情報のみ）                |
| `email.smtp.secure`                | `DOWNFORCE_EMAIL_SMTP_SECURE`                | -              | SMTP暗号化方式                             |
| `email.security.ignore_tls_errors` | `DOWNFORCE_EMAIL_SECURITY_IGNORE_TLS_ERRORS` | `false`        | TLS証明書検証をスキップ                    |
| `email.security.allow_unsafe_html` | `DOWNFORCE_EMAIL_SECURITY_ALLOW_UNSAFE_HTML` | `false`        | HTMLサニタイゼーションを無効化             |

#### メールアドレスのプレースホルダ

`email.from` および `email.reply_to` フィールドでは、以下のプレースホルダが利用可能です（大文字小文字を区別しません）：

- `{report_id}`: レポートID全体（例: `report-20240101-120000`）
- `{timestamp}`: タイムスタンプ部分（例: `20240101-120000`）
- `{date}`: 日付部分（例: `20240101`）
- `{time}`: 時刻部分（例: `120000`）

使用例：
```yaml
email:
  from: "abuse+{report_id}@example.com"    # → abuse+report-20240101-120000@example.com
  reply_to: "reply-{timestamp}@example.com" # → reply-20240101-120000@example.com
````

**重要**: IMAP/SMTP
URIの認証情報（ユーザー名・パスワード）にはプレースホルダを使用できません。サーバー認証には固定値のみが使用されます。

## 3. 参照

- ターゲット設定: `evidence.yaml` (コマンドライン引数 `-c` で指定)
- レポートテンプレート: `doc/Report-template.md`
