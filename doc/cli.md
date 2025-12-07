# down-force CLI コマンド一覧

## メインコマンド

### 1. `down-force lite run` 🟡

フィッシング証拠収集のメイン機能

```bash
down-force lite run -c evidence.yaml [flags]

Flags:
  -c, --config string          設定ファイルパス（必須）
  -o, --output string          出力ディレクトリ（デフォルト: ./reports）
  -p, --parallel int           並列実行数（デフォルト: 6）
      --no-screenshot          スクリーンショット無効
      --no-har                 HAR出力無効
      --no-html                初期HTML取得無効
      --no-whois               WHOIS検索無効
      --timeout duration       全体タイムアウト
  -v, --verbose                詳細ログ
      --dry-run                実行内容の確認のみ
      --access-ip string       アクセス元IPv4を手動指定
      --access-ipv6 string     アクセス元IPv6を手動指定
      --access-location string アクセス元ロケーションを手動指定
```

## 設定ファイル管理

### 2. `down-force lite init` 🟡

設定ファイルテンプレートの生成

```bash
down-force lite init [filename] [flags]

Flags:
  -i, --interactive    インタラクティブ生成
      --minimal        最小テンプレート（UA 1つのみ）
      --stdout         標準出力に出力
  -v, --version        仕様の破壊的変更による動作不良の防止

Examples:
  down-force init                          # evidence.yaml を生成
  down-force init myconfig.yaml            # myconfig.yaml を生成
  down-force init --interactive            # 対話形式で生成
  down-force init --minimal                # 最小構成で生成
  down-force init --stdout                 # 標準出力
```

### 3. `down-force lite validate` 🟡

設定ファイルのバリデーション

```bash
down-force lite validate <config-file> [flags]

Flags:
      --strict    厳密検証（UA名の重複チェックなど）

Examples:
  down-force validate evidence.yaml
  down-force validate evidence.yaml --strict
```

### 4. `down-force lite complete` 🟡

設定ファイルのUA文字列自動補完

```bash
down-force lite complete <config-file>

Examples:
  down-force lite complete evidence.yaml
  # -> user_agent_string が自動追加される（べき等性）
```

## キャッシュ管理

### 5. `down-force cache` 🟡

アクセス情報キャッシュの管理

#### 5.1 `down-force cache refresh` 🟡

アクセス情報の取得とキャッシュ更新

```bash
down-force cache refresh

# アクセス情報を取得してキャッシュ
# 複数APIで整合性チェック
# 不一致時はエラーで終了
```

#### 5.2 `down-force cache show` 🟡

キャッシュ情報の表示

```bash
down-force cache show

# 現在のキャッシュ内容を表示
# - IPv4/IPv6
# - ロケーション
# - ASN/ISP
# - キャッシュ有効期限
```

#### 5.3 `down-force cache clear` 🟡

キャッシュのクリア

```bash
down-force cache clear

# 古いキャッシュを削除
```

## レポート管理

## グローバルフラグ

すべてのコマンドで使用可能

```bash
Flags:
  -h, --help       ヘルプ表示
  -v, --version    バージョン表示 ✅
      --config     アプリケーション設定ファイルパス（~/.config/down-force/config.yaml）
```

## 使用例フロー

```bash
# 1. 初期設定
down-force lite init evidence.yaml --interactive

# 2. アクセス情報をキャッシュ（推奨）
down-force cache refresh

# 3. 設定ファイル検証
down-force lite validate evidence.yaml

# 4. 証拠収集実行
down-force lite run -c evidence.yaml

# 5. レポート確認
ls report-GE3TMNJQGY3DOOJZBI/

# other キャッシュ確認
down-force cache show
```

## 将来の拡張予定

現在は `lite` モードのみ実装。将来的に以下のモードを追加可能：

```bash
down-force full      # フル機能版（より詳細な分析）
down-force batch     # バッチ処理（複数URL）
down-force monitor   # 継続監視モード
down-force diff      # 差分検出モード
```
