# IMAP下書き保存機能

`down-force`は、証拠収集レポートから生成したメールをIMAPサーバーの下書きフォルダに保存する機能をサポートしています。

## 概要

`email draft`コマンドは以下の動作をサポートします：

- `.eml`ファイルとしてのエクスポート
- IMAPサーバーへの下書き保存
- ターミナルでのプレビュー表示

**デフォルト動作**:
フラグを指定しない場合、`.eml`ファイルのエクスポートとIMAP保存の両方を実行します。

以下のような説明が適切だと思います。
思想が伝わり、かつ冗長にならない形にしています。

---

## なぜ IMAP 下書き保存機能があるのか

`down-force` は、証拠収集レポートを **即座に送信することが常に最適とは限らない** 、という前提で設計されています。

IMAP 下書き保存機能は、生成したメールを **送信せずに下書きとして保存** することで、次の課題を解決します。

- **最終確認を CUI 以外で行える**
  CLI 上の表示だけでなく、普段使い慣れたメールクライアントで
  内容・添付・表示・宛先を目視確認できます。
  また、第三者によるレビューや役割分担も可能です。

- **誤送信リスクを下げる**
  CLI では一度の実行が即送信につながるため、心理的・運用的な負担があります。
  下書き保存にすることで「送信」という行為に時間を空けることができます。

- **配信制限を回避しやすい**
  下書き作成は多くの場合制限がなく、
  後から手動で一斉送信することで API のレート制限を受けにくくなります。

この機能は、 **安全性・確認性・運用現実性を重視した送信フロー** を実現するためのものです。
直接送信する SMTP や API 経由の配信に 並ぶ有効な選択肢となります。

## IMAP URI形式

IMAP接続には、HTTPSと同様の非公式標準URI形式を使用します：

```
imap://username:password@host:port
```

**注意**:
ユーザー名やパスワードに`@`などの特殊文字が含まれる場合は、パーセントエンコーディングが必要です。

### パーセントエンコーディング

RFC 2396により、URIの予約文字（reserved
characters）は、文字列の一部として使用する場合にエンコードが必要です。

**特に注意が必要な文字**:

- `@` → `%40`
- `:` → `%3A`
- `/` → `%2F`
- `?` → `%3F`
- `#` → `%23`
- `[` → `%5B`
- `]` → `%5D`

**例**: ユーザー名が`user@example.com`の場合

```
# 誤り（@が2つあり、どちらがユーザー情報とホストの区切りか判別不可）
imap://user@example.com:password@imap.example.com:993

# 正しい（ユーザー名の@を%40にエンコード）
imap://user%40example.com:password@imap.example.com:993
```

### URI形式の例

#### Gmail

```
# ユーザー名の@を%40にエンコード
imap://user%40gmail.com:app-password@imap.gmail.com:993
```

**注意**: Gmailを使用する場合は、アプリパスワードが必要です。

1. Googleアカウントの2段階認証を有効化
2. [アプリパスワード](https://myaccount.google.com/apppasswords)を生成
3. 生成されたパスワードをURIに使用（16文字のアプリパスワードはそのまま使用可能）
4. [高度な保護オプション](https://landing.google.com/advancedprotection/) を利用しているユーザまたは組織ではご利用いただけません。

#### Outlook / Microsoft 365

```
# ユーザー名の@を%40にエンコード

imap://user%40outlook.com:password@outlook.office365.com:993
```

#### 自己ホストDovecot

```
imap://admin:secretpass@mail.example.com:993
```

## URI形式検証

`down-force`は以下のURI形式の基本的な検証のみを実施します：

- **スキーマ**: `imap://`または`imaps://`であること

- **ホスト名**: ホスト名が存在すること
- **ポート**: ポート番号が数値であること（デフォルト: 993）
- **認証情報**: ユーザー名とパスワードが含まれていること

**整合性チェックは実施しません**：

- `secure: None`設定時にパスワードが設定されている
- ポート番号とセキュリティ設定の不整合（例: ポート143でSSL指定）

これらの設定ミスがあっても、ツールは直ちにIMAP認証を試み、サーバーからのエラー応答をそのまま表示します。

## セキュリティ設定

### `secure`設定

IMAP接続の暗号化方法を指定します：

| 値         | 説明                              | 推奨ポート |
| ---------- | --------------------------------- | ---------- |
| `SSL`      | 接続開始時からTLS暗号化（IMAPS）  | 993        |
| `STARTTLS` | 接続後にSTARTTLSコマンドでTLS開始 | 143        |
| `None`     | 暗号化なし（**非推奨**）          | 143        |

**推奨**: 本番環境では`STARTTLS`/`SSL`（ポート993）を使用してください。

### `--ignore-tls-errors`フラグ

**警告**: 中間者攻撃のリスクがあります。

```bash
# 開発環境での使用例
down-force email draft --upload --ignore-tls-errors
```

## `\Drafts`メールボックスの自動検出

### RFC 6154 SPECIAL-USE属性

`down-force`は、RFC
6154で定義されたSPECIAL-USE属性を使用して`\Drafts`メールボックスを自動検出します：

1. `LIST`コマンドで全メールボックスをSPECIAL-USE属性付きで取得
2. `\Drafts`属性を持つメールボックスを検索
3. 見つかった場合、そのメールボックスに下書きを保存

### フォールバック動作

`\Drafts`属性のメールボックスが存在しない場合：

1. `draft_folder`設定で指定されたメールボックスが存在するか確認
2. 存在する場合はそのメールボックスを使用
3. どちらも存在しない場合、`Drafts-down-force`メールボックスを新規作成

**作成されるメールボックス名**: `Drafts-down-force`

```
INBOX
├── Sent
├── Trash
└── Drafts-down-force  ← 自動作成
```

## タイムアウト設定

### デフォルトタイムアウト

IMAP接続のデフォルトタイムアウトは**30秒**です。これは`network.timeout`設定と同じ値で、`internal/network/reachability.go`のタイムアウト値を再利用しています。

### 設定ファイルでのオーバーライド

`~/.config/down-force/config.yaml`:

```yaml
email:
  imap:
    uri: "imap://user@example.com:password@imap.example.com:993"
    secure: "SSL"
    draft_folder: "INBOX.Drafts"
    timeout: 60 # 秒単位（デフォルト: 30）
```

### 環境変数でのオーバーライド

```bash
export DOWNFORCE_EMAIL_IMAP_TIMEOUT=60
```

### CLIフラグでのオーバーライド（最優先）

```bash
down-force email draft --upload --imap-timeout 120
```

**優先順位**: CLIフラグ > 環境変数 > 設定ファイル > デフォルト(30秒)

## 設定例

### 最小設定

`~/.config/down-force/config.yaml`:

```yaml
email:
  from: "abuse@example.com" # プレースホルダ対応: abuse+{report_id}@example.com
  imap:
    uri: "imap://user%40example.com:password@imap.example.com:993" # @を%40にエンコード
    secure: "SSL"
```

### 完全な設定

```yaml
email:
  from: "abuse+{report_id}@example.com" # プレースホルダでレポートIDを埋め込み
  reply_to: "" # 未指定の場合はReply-Toヘッダーをセットしない

  imap:
    uri: "imap://user%40example.com:password@imap.example.com:993" # @を%40にエンコード
    secure: "SSL"
    draft_folder: "INBOX.Drafts"
    timeout: 30
  smtp:
    uri: "smtp://user%40example.com:password@smtp.example.com:587" # @を%40にエンコード
    secure: "STARTTLS"
  mime_ype: "multipart/alternative"

  security:
    ignore_tls_errors: false
    allow_unsafe_html: false
```

**重要**:

- IMAP/SMTP
  URIの認証情報（ユーザー名・パスワード）では**プレースホルダは使用できません**
- プレースホルダは`email.from`および`email.reply_to`フィールドでのみ使用可能です
- レポートごとに異なるメールアドレスを使用したい場合は、`email.from`に`abuse+{report_id}@example.com`などを設定してください

## 使用例

### 基本的な使用方法

```bash
# デフォルト: .emlファイル保存 + IMAP保存
down-force email draft

# .emlファイルのみ保存
down-force email draft --export

# IMAP保存のみ
down-force email draft --upload

# プレビュー表示のみ
down-force email draft --preview
```

### 開発環境での使用

```bash
# 自己署名証明書を使用する開発IMAPサーバー
down-force email draft --upload --ignore-tls-errors

# タイムアウトを120秒に延長
down-force email draft --upload --imap-timeout 120
```

### 特定のレポートを指定

```bash
# report-20240101-120000ディレクトリのレポートを使用
down-force email draft --upload --report report-20240101-120000
```

## トラブルシューティング

### 認証エラー

```
IMAP authentication failed: authentication failed
```

**解決方法**:

- ユーザー名とパスワードを確認
- Gmailの場合、アプリパスワードを使用しているか確認
- 2段階認証が有効になっているか確認

### 接続タイムアウト

```
Failed to connect to IMAP server: dial tcp: i/o timeout
```

**解決方法**:

- ホスト名とポート番号を確認
- ファイアウォールでポート993が開放されているか確認

- `--imap-timeout`フラグでタイムアウトを延長

### TLS証明書エラー

```
Failed to connect to IMAP server: x509: certificate signed by unknown authority
```

**解決方法**:

- 開発環境の場合: `--ignore-tls-errors`フラグを使用
- 本番環境の場合: 証明書の有効性を確認し、正しいCA証明書をインストール

### メールボックスが見つからない

```
No Drafts mailbox found, creating fallback: Drafts-down-force
```

**説明**:
これは通常の動作です。`Drafts-down-force`メールボックスが自動作成され、次回以降はこのメールボックスが使用されます。

## 設定の初期化

プレースホルダ機能

**重要**:
プレースホルダは`email.from`と`email.reply_to`フィールドでのみ使用可能です。IMAP/SMTP
URIの認証情報では使用できません。

### 利用可能なプレースホルダ

- `{report_id}` - レポートディレクトリ名全体（例: `report-20240101-120000`）
- `{timestamp}` - タイムスタンプ部分（例: `20240101-120000`）
- `{date}` - 日付部分（例: `20240101`）
- `{time}` - 時刻部分（例: `120000`）

プレースホルダは大文字小文字を区別しません（`{REPORT_ID}`も使用可能）。

### 使用例

```yaml
email:
  from: "abuse+{report_id}@example.com"
  # レポート report-20240101-120000 の場合
  # → abuse+report-20240101-120000@example.com

  reply_to: "noreply-{date}@example.com"
  # → noreply-20240101@example.com
```

**安全性**:

- プレースホルダ展開後、メールアドレスの妥当性を自動検証（RFC 5322準拠）

- 未解決のプレースホルダがある場合はエラー
- 不正な文字を含む場合はメール送信前にエラー

詳細は[app-behavior-config.md](app-behavior-config.md)を参照してください。

## 環境変数マッピング

| YAML設定キー           | 環境変数                   | デフォルト値 |
| ---------------------- | -------------------------- | ------------ |
| `email.from`           | `DOWNFORCE_EMAIL_FROM`     | -            |
| `email.reply_to`       | `DOWNFORCE_EMAIL_REPLY_TO` | -            |
| down-force config init |                            |              |

```
対話的なプロンプトに従って、IMAP/SMTP設定を入力してください。

## 環境変数マッピング

| YAML設定キー                       | 環境変数                                     | デフォルト値   |
| ---------------------------------- | -------------------------------------------- | -------------- |
| `email.imap.uri`                   | `DOWNFORCE_EMAIL_IMAP_URI`                   | -              |
| `email.imap.secure`                | `DOWNFORCE_EMAIL_IMAP_SECURE`                | -              |
| `email.imap.draft_folder`          | `DOWNFORCE_EMAIL_IMAP_DRAFT_FOLDER`          | `INBOX.Drafts` |
| `email.imap.timeout`               | `DOWNFORCE_EMAIL_IMAP_TIMEOUT`               | `30`           |
| `email.security.ignore_tls_errors` | `DOWNFORCE_EMAIL_SECURITY_IGNORE_TLS_ERRORS` | `false`        |

## 参考資料

- [RFC 3501: IMAP4rev1](https://datatracker.ietf.org/doc/html/rfc3501)
- [RFC 6154: IMAP LIST Extension for Special-Use Mailboxes](https://datatracker.ietf.org/doc/html/rfc6154)
- [go-imap/v2 Documentation](https://pkg.go.dev/github.com/emersion/go-imap/v2)
```
