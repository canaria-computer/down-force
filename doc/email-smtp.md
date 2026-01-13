# SMTPメール送信機能

`down-force`は、証拠収集レポートから生成したメールをSMTPサーバー経由で送信する機能をサポートしています。

## 概要

`email send-with-confirm`および`email resend`コマンドは、SMTPサーバーを使用してメールを送信します：

- **send-with-confirm**: 証拠レポートから新規メールを作成して送信
- **resend**: 保存済み.emlファイルを再送信

**主な機能**:

- インタラクティブモードと標準入力モードの両対応
- 送信前のプレビューと確認プロンプト
- 自動リトライ機能（3回、指数バックオフ）
- 送信失敗時の.eml自動保存
- Message-ID生成によるメール追跡

---

## なぜ send-with-confirm コマンドなのか

`down-force`は、メール送信における**誤送信リスクの最小化**と**自動化の両立**を重視して設計されています。

### 確認プロンプトの重要性

- **誤送信の防止**
  CLI操作では、一度のコマンド実行が即座に送信につながります。
  確認プロンプトを挟むことで、送信前に内容を最終確認できます。

- **安全な自動化**
  `--no-confirm`フラグまたは標準入力モードを使用することで、
  確認プロンプトをスキップして自動送信も可能です。

- **失敗時の復旧**
  送信失敗時に.emlファイルとして自動保存されるため、
  `resend`コマンドで簡単に再送信できます。

この設計により、**手動操作での安全性と、CI/CD環境での自動化**の両方を実現しています。

---

## SMTP URI形式

SMTP接続には、IMAP同様の非公式標準URI形式を使用します：

```
smtp://username:password@host:port
```

**注意**:
ユーザー名やパスワードに`@`などの特殊文字が含まれる場合は、パーセントエンコーディングが必要です。

### パーセントエンコーディング

**特に注意が必要な文字**:

- `@` → `%40`
- `:` → `%3A`
- `/` → `%2F`
- `?` → `%3F`
- `#` → `%23`

**例**: ユーザー名が`user@example.com`の場合

```bash
# 誤り（@が2つあり、どちらがユーザー情報とホストの区切りか判別不可）
smtp://user@example.com:password@smtp.example.com:587

# 正しい（ユーザー名の@を%40にエンコード）
smtp://user%40example.com:password@smtp.example.com:587
```

### URI形式の例

#### Gmail

```bash
# STARTTLS（推奨）
smtp://user%40gmail.com:app-password@smtp.gmail.com:587

# SSL/TLS
smtps://user%40gmail.com:app-password@smtp.gmail.com:465
```

**注意**: Gmailを使用する場合は、アプリパスワードが必要です。

#### Outlook / Microsoft 365

```bash
smtp://user%40outlook.com:password@smtp-mail.outlook.com:587
```

---

## 設定方法

### 1. 設定ファイル

`~/.config/down-force/config.yaml`:

```yaml
email:
  from: "reporter@example.com"
  reply_to: "security@example.com"  # オプション
  smtp:
    uri: "smtp://user%40example.com:password@smtp.example.com:587"
    secure: "STARTTLS"  # "SSL", "STARTTLS", "None"
    auth_type: "AUTO"   # "AUTO", "PLAIN", "LOGIN", "CRAM-MD5"
    timeout: 30         # タイムアウト秒数（デフォルト: 30）
  mime_type: "multipart/alternative"  # または "text/plain"
```

### 2. 環境変数

```bash
export DOWNFORCE_EMAIL_FROM="reporter@example.com"
export DOWNFORCE_EMAIL_REPLY_TO="security@example.com"
export DOWNFORCE_EMAIL_SMTP_URI="smtp://user%40example.com:password@smtp.example.com:587"
export DOWNFORCE_EMAIL_SMTP_SECURE="STARTTLS"
export DOWNFORCE_EMAIL_SMTP_AUTH_TYPE="AUTO"
export DOWNFORCE_EMAIL_SMTP_TIMEOUT="30"
```

### 3. 初期設定ウィザード

```bash
down-force config init
```

対話的に設定を行えます。

---

## 基本的な使い方

### send-with-confirm: 新規メール送信

#### インタラクティブモード（デフォルト）

```bash
down-force email send-with-confirm
```

1. 最新のレポートディレクトリを自動検出
2. 宛先入力フォームが表示される
   - From/Reply-To: 設定から自動入力
   - To/CC/BCC: 複数アドレス入力可能（改行またはセミコロン区切り）
3. メールのプレビューが表示される
4. 送信確認プロンプトが表示される
5. 確認後、SMTP経由で送信

#### 標準入力モード（CI/自動化向け）

```bash
cat <<EOF | down-force email send-with-confirm
to:recipient1@example.com
to:recipient2@example.com
cc:manager@example.com
bcc:archive@example.com
EOF
```

**特徴**:

- 確認プロンプトは自動的にスキップされる
- 入力形式: `prefix:email-address`（1行に1アドレス）
- サポートされるプレフィックス: `to:`, `cc:`, `bcc:`

#### 特定のレポートディレクトリを指定

```bash
down-force email send-with-confirm --report report-MjAyNjAxMDgtMTc0NTE1
```

#### 確認プロンプトをスキップ

```bash
# インタラクティブモードで確認をスキップ
down-force email send-with-confirm --no-confirm
```

---

### resend: .emlファイルの再送信

送信失敗時やメール内容の修正後に使用します。

#### 基本的な再送信

```bash
down-force email resend report-MjAyNjAxMDgtMTc0NTE1/report.eml
```

元の宛先とMessage-IDを保持したまま再送信します。

#### 宛先を編集して再送信

```bash
down-force email resend report.eml --edit-recipients
```

インタラクティブフォームで宛先を編集できます。

#### Message-IDを再生成して再送信

```bash
down-force email resend report.eml --regenerate-message-id
```

新しいMessage-IDを生成します（メール追跡用）。

#### 組み合わせ

```bash
down-force email resend report.eml \
  --edit-recipients \
  --regenerate-message-id \
  --no-confirm
```

---

## 高度な設定

### 暗号化モード

#### STARTTLS（推奨）

ポート587で使用される標準的な暗号化方式です。

```yaml
smtp:
  uri: "smtp://user:pass@smtp.example.com:587"
  secure: "STARTTLS"
```

#### SSL/TLS

ポート465で使用される、接続時から暗号化される方式です。

```yaml
smtp:
  uri: "smtps://user:pass@smtp.example.com:465"
  secure: "SSL"
```

#### None（暗号化なし・非推奨）

```yaml
smtp:
  uri: "smtp://user:pass@smtp.example.com:25"
  secure: "None"
```

**警告**: 本番環境では使用しないでください。

---

### 認証タイプ

#### AUTO（推奨・デフォルト）

サーバーがサポートする最適な認証方式を自動選択します。

```yaml
smtp:
  auth_type: "AUTO"
```

#### PLAIN

平文認証（TLS/SSL経由で使用）。

```yaml
smtp:
  auth_type: "PLAIN"
```

#### LOGIN

Microsoft Exchange/Outlookで一般的な認証方式。

```yaml
smtp:
  auth_type: "LOGIN"
```

#### CRAM-MD5

チャレンジ・レスポンス認証（より安全）。

```yaml
smtp:
  auth_type: "CRAM-MD5"
```

---

### タイムアウト設定

#### 設定ファイル

```yaml
smtp:
  timeout: 60  # 60秒
```

#### コマンドラインフラグ（優先度高）

```bash
down-force email send-with-confirm --smtp-timeout 60
```

**優先順位**:

1. コマンドラインフラグ（`--smtp-timeout`）
2. 設定ファイル（`email.smtp.timeout`）
3. デフォルト値（30秒）

---

### リトライ設定

送信失敗時、自動的に3回までリトライします。

**リトライ間隔（指数バックオフ）**:

- 1回目の失敗: 1秒待機
- 2回目の失敗: 2秒待機
- 3回目の失敗: 4秒待機（最大8秒まで）

**リトライされるエラー**:

- タイムアウトエラー
- 一時的なネットワークエラー（接続拒否、接続リセット）
- 一時的なサーバーエラー（4xxコード）

**リトライされないエラー**:

- 認証エラー
- 永続的なサーバーエラー（5xxコード）

リトライ設定は現在固定です。

---

### Message-ID生成

Message-IDはメール追跡とスレッド管理に使用されます。

#### デフォルト動作

自動的にMessage-IDを生成します：

```
<sender#ReportID%random@domain.com>
```

#### Message-ID生成をスキップ

```bash
down-force email send-with-confirm --no-set-message-id
```

メールサーバーがMessage-IDを割り当てます。

---

## プレビュー表示

送信前に2段階でプレビューが表示されます。

### Stage 1: ヘッダー情報

```
INFO  === Email Preview ===
INFO  Subject: Phishing Abuse [Takedown Request] | ex***le.com #CaseId=ABC123
INFO  From: reporter@example.com
INFO  Reply-To: security@example.com
INFO  To: recipient@example.com
INFO  Cc: manager@example.com
INFO  Bcc: archive@example.com
```

### Stage 2: メール本文

Markdownレンダリングされた本文がターミナルに表示されます。

---

## 送信失敗時の動作

### 自動.eml保存

送信が失敗すると、メールは自動的に`report.eml`として保存されます：

```
ERROR Failed to send email: connection timeout
INFO  Email saved to: /path/to/report-MjAyNjAxMDgtMTc0NTE1/report.eml
INFO  To resend, use:
INFO    down-force email resend /path/to/report-MjAyNjAxMDgtMTc0NTE1/report.eml
```

### .emlファイルの内容

- **完全なメールヘッダー**: Subject, From, Reply-To, Date, Message-ID
- **受信者情報**: To, Cc, Bcc（すべて保存されます）
- **メール本文**: HTML/プレーンテキスト
- **添付ファイル情報**（実際のファイルは含まれない）

### 再送信

```bash
down-force email resend /path/to/report.eml
```

元の内容をそのまま保持して再送信します。

---

## CI/CD統合

### GitHub Actions

```yaml
- name: Send phishing report
  run: |
    cat <<EOF | down-force email send-with-confirm
    to:security-team@example.com
    cc:manager@example.com
    EOF
  env:
    DOWNFORCE_EMAIL_SMTP_URI: ${{ secrets.SMTP_URI }}
    DOWNFORCE_EMAIL_FROM: ${{ secrets.EMAIL_FROM }}
```

### GitLab CI

```yaml
send_report:
  script:
    - echo "to:security@example.com" | down-force email send-with-confirm
  variables:
    DOWNFORCE_EMAIL_SMTP_URI: ${SMTP_URI}
    DOWNFORCE_EMAIL_FROM: ${EMAIL_FROM}
```

### Jenkins

```groovy
withCredentials([string(credentialsId: 'smtp-uri', variable: 'SMTP_URI')]) {
    sh '''
        echo "to:recipient@example.com" | \
        DOWNFORCE_EMAIL_SMTP_URI="${SMTP_URI}" \
        down-force email send-with-confirm
    '''
}
```

---

## セキュリティ設定

### TLS検証の無効化（開発環境のみ）

自己署名証明書を使用する開発環境で使用します。

```bash
down-force email send-with-confirm --ignore-tls-errors
```

または設定ファイル：

```yaml
email:
  security:
    ignore_tls_errors: true
```

**警告**: 本番環境では絶対に使用しないでください。

### HTML埋め込みの許可（信頼できるソースのみ）

```bash
down-force email send-with-confirm --allow-unsafe-html
```

または設定ファイル：

```yaml
email:
  security:
    allow_unsafe_html: true
```

**警告**: XSSリスクがあるため、信頼できるソース以外では使用しないでください。

---

## トラブルシューティング

### 認証エラー

```
ERROR Failed to connect to SMTP server: authentication failed
```

**解決方法**:

1. ユーザー名とパスワードを確認
2. アプリパスワードが必要な場合は生成
3. 認証タイプを変更してみる（`LOGIN`や`PLAIN`）

### 接続タイムアウト

```
ERROR Failed to send email: connection timeout
```

**解決方法**:

1. タイムアウト値を増やす: `--smtp-timeout 60`
2. ネットワーク接続を確認
3. ファイアウォール設定を確認
4. SMTPサーバーのポート番号を確認

### TLS証明書エラー

```
ERROR Failed to connect to SMTP server: x509: certificate signed by unknown authority
```

**解決方法**:

1. 自己署名証明書の場合: `--ignore-tls-errors`（開発環境のみ）
2. システムのCA証明書を更新
3. SMTPサーバーの証明書を確認

### ポート接続エラー

```
ERROR Failed to connect to SMTP server: connection refused
```

**解決方法**:

1. 正しいポート番号を確認（587=STARTTLS, 465=SSL, 25=平文）
2. ファイアウォールでポートが開いているか確認
3. SMTPサーバーが稼働しているか確認

---

## よくある質問

### Q: 複数の宛先に一括送信できますか？

A: はい、To/CC/BCCフィールドで複数のアドレスを指定できます。

インタラクティブモード:

```
To: user1@example.com
    user2@example.com
    user3@example.com
```

標準入力モード:

```bash
cat <<EOF | down-force email send-with-confirm
to:user1@example.com
to:user2@example.com
to:user3@example.com
EOF
```

### Q: 添付ファイルは送信されますか？

A: はい、レポートに含まれるスクリーンショットが自動的に添付されます。

### Q: BCCは.emlファイルに保存されますか？

A: はい、ローカルコピーとして完全な情報が保存されます。実際の送信時にBCC情報は受信者には見えません。

### Q: Message-IDは何に使用されますか？

A: メールの一意識別とスレッド管理に使用されます。再送信時に`--regenerate-message-id`を使用しない限り、元のIDが保持されます。

### Q: 送信失敗後、手動で.emlファイルを編集できますか？

A: はい、.emlファイルはRFC 5322形式の標準テキストファイルなので、テキストエディタで編集可能です。

### Q: HTMLメールとプレーンテキスト、どちらが送信されますか？

A: 設定ファイルの`email.mime_type`で制御できます：

- `multipart/alternative`: HTML + プレーンテキスト両方（推奨）
- `text/plain`: プレーンテキストのみ

---

## 関連コマンド

- `down-force email draft`: IMAPに下書き保存または.eml出力
- `down-force config init`: 設定ウィザード
- `down-force config show`: 現在の設定を表示
- `down-force run`: 証拠収集を実行

---

## セキュリティベストプラクティス

1. **パスワード管理**
   - 設定ファイルにパスワードを直接書かない
   - 環境変数またはシークレット管理ツールを使用

2. **暗号化**
   - 常にSTARTTLSまたはSSL/TLSを使用
   - `secure: "None"`は開発環境のみ

3. **認証**
   - 可能な限りアプリパスワードを使用
   - 2段階認証を有効化

4. **権限管理**
   - 設定ファイルのパーミッションを制限（600または400）
   - CI/CD環境ではシークレット変数を使用

5. **ログ**
   - パスワードはログに出力されない
   - デバッグログでも機密情報は隠蔽される

---

## 参考資料

- [RFC 5321 - SMTP](https://www.rfc-editor.org/rfc/rfc5321)
- [RFC 3207 - STARTTLS](https://www.rfc-editor.org/rfc/rfc3207)
- [RFC 5322 - Internet Message Format](https://www.rfc-editor.org/rfc/rfc5322)
- [RFC 4954 - SMTP Authentication](https://www.rfc-editor.org/rfc/rfc4954)
