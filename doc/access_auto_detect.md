# アクセス情報自動取得の詳細設計

## 1. キャッシュ戦略

### 1.1 キャッシュ設計方針

```go
// internal/utils/access_info.go

const (
    CacheValidityDuration = 6 * time.Hour
    CacheFileName         = "access_info_cache.json"
)

type CachedAccessInfo struct {
    Data      AccessInfo `json:"data"`
    CachedAt  time.Time  `json:"cached_at"`
    ExpiresAt time.Time  `json:"expires_at"`
    CacheKey  string     `json:"cache_key"`
}

// 6時間ごとに一意なキャッシュキーを生成
func generateCacheKey() string {
    now := time.Now()
    // 6時間単位で切り捨て (0, 6, 12, 18時)
    rounded := now.Truncate(6 * time.Hour)
    return rounded.Format("2006-01-02T15")
}

// キャッシュディレクトリパスを取得
func getCacheDir() string {
    return filepath.Join(os.TempDir(), "down-force-cache")
}

func getCachePath() string {
    return filepath.Join(getCacheDir(), CacheFileName)
}
```

### 1.2 キャッシュ管理フロー

```
1. キャッシュキー生成 (6時間単位)
   ↓
2. キャッシュファイル存在確認
   ↓
3. キャッシュキーが一致するか確認
   ├─ 一致 → キャッシュを使用
   └─ 不一致 → 新規取得
   ↓
4. 新規取得の場合
   ├─ 複数APIから並行取得
   ├─ 結果の整合性チェック
   ├─ 一致 → キャッシュ保存
   └─ 不一致 → 警告＋手動入力要求
```

## 2. パブリックIP取得API設定

### 2.1 API定義

```go
// internal/utils/ip_providers.go

type IPProvider struct {
    Name         string
    IPv4URL      string
    IPv6URL      string
    NeedsCurlUA  bool
    ParseFunc    func([]byte) (string, error)
    Priority     int  // 優先度 (低いほど優先)
}

var IPProviders = []IPProvider{
    {
        Name:        "ipify",
        IPv4URL:     "https://api.ipify.org?format=json",
        IPv6URL:     "https://api64.ipify.org?format=json",
        NeedsCurlUA: false,
        ParseFunc:   parseIPifyResponse,
        Priority:    1,
    },
    {
        Name:        "icanhazip",
        IPv4URL:     "https://ipv4.icanhazip.com",
        IPv6URL:     "https://ipv6.icanhazip.com",
        NeedsCurlUA: false,
        ParseFunc:   parsePlainTextResponse,
        Priority:    2,
    },
    {
        Name:        "ip.me",
        IPv4URL:     "https://api.ip.me",
        IPv6URL:     "https://api6.ip.me",
        NeedsCurlUA: true,
        ParseFunc:   parsePlainTextResponse,
        Priority:    3,
    },
    {
        Name:        "ident.me",
        IPv4URL:     "https://v4.ident.me",
        IPv6URL:     "https://v6.ident.me",
        NeedsCurlUA: true,
        ParseFunc:   parsePlainTextResponse,
        Priority:    4,
    },
}

func parseIPifyResponse(body []byte) (string, error) {
    var result struct {
        IP string `json:"ip"`
    }
    if err := json.Unmarshal(body, &result); err != nil {
        return "", err
    }
    return result.IP, nil
}

func parsePlainTextResponse(body []byte) (string, error) {
    return strings.TrimSpace(string(body)), nil
}
```

### 2.2 GeoIP API定義

```go
type GeoIPProvider struct {
    Name      string
    URL       string
    RateLimit string  // 説明用
    ParseFunc func([]byte, string) (*GeoIPInfo, error)
    Priority  int
}

type GeoIPInfo struct {
    IP       string
    Country  string
    City     string
    Region   string
    ASN      string
    ISP      string
    Org      string
}

var GeoIPProviders = []GeoIPProvider{
    {
        Name:      "ipinfo.io",
        URL:       "https://ipinfo.io/%s/json",
        RateLimit: "1000/day (free)",
        ParseFunc: parseIPInfoResponse,
        Priority:  1,
    },
    {
        Name:      "ip-api.com",
        URL:       "https://ip-api.com/json/%s",
        RateLimit: "45/minute (free)",
        ParseFunc: parseIPAPIResponse,
        Priority:  2,
    },
}

func parseIPInfoResponse(body []byte, ip string) (*GeoIPInfo, error) {
    var result struct {
        IP       string `json:"ip"`
        City     string `json:"city"`
        Region   string `json:"region"`
        Country  string `json:"country"`
        Org      string `json:"org"`
    }
    if err := json.Unmarshal(body, &result); err != nil {
        return nil, err
    }

    // ASNとISPを分離
    asn, isp := parseOrgField(result.Org)

    return &GeoIPInfo{
        IP:      result.IP,
        Country: result.Country,
        City:    result.City,
        Region:  result.Region,
        ASN:     asn,
        ISP:     isp,
        Org:     result.Org,
    }, nil
}

func parseIPAPIResponse(body []byte, ip string) (*GeoIPInfo, error) {
    var result struct {
        Status  string `json:"status"`
        Country string `json:"country"`
        City    string `json:"city"`
        Region  string `json:"regionName"`
        AS      string `json:"as"`
        ISP     string `json:"isp"`
        Org     string `json:"org"`
    }
    if err := json.Unmarshal(body, &result); err != nil {
        return nil, err
    }

    if result.Status == "fail" {
        return nil, errors.New("API returned failure status")
    }

    // ASフィールドからASN番号を抽出
    asn := extractASN(result.AS)

    return &GeoIPInfo{
        IP:      ip,
        Country: result.Country,
        City:    result.City,
        Region:  result.Region,
        ASN:     asn,
        ISP:     result.ISP,
        Org:     result.Org,
    }, nil
}

// "AS15169 Google LLC" -> "AS15169", "Google LLC"
func parseOrgField(org string) (string, string) {
    parts := strings.SplitN(org, " ", 2)
    if len(parts) == 2 && strings.HasPrefix(parts[0], "AS") {
        return parts[0], parts[1]
    }
    return "", org
}

func extractASN(as string) string {
    // "AS15169 Google LLC" -> "AS15169"
    parts := strings.Fields(as)
    if len(parts) > 0 && strings.HasPrefix(parts[0], "AS") {
        return parts[0]
    }
    return as
}
```

## 3. アクセス情報取得ロジック

### 3.1 メイン取得処理

```go
// internal/utils/access_info.go

type AccessInfoResult struct {
    IPv4     string
    IPv6     string
    GeoInfo  *GeoIPInfo
    Error    error
    Warnings []string
}

// アクセス情報を取得（キャッシュ優先）
func GetAccessInfo(forceRefresh bool) (*AccessInfoResult, error) {
    // キャッシュチェック
    if !forceRefresh {
        if cached, ok := loadCache(); ok {
            log.Println("Using cached access info")
            return cachedToResult(cached), nil
        }
    }

    // 新規取得
    result, err := fetchAccessInfo()
    if err != nil {
        return nil, err
    }

    // キャッシュ保存
    if err := saveCache(result); err != nil {
        log.Printf("Warning: failed to cache access info: %v", err)
    }

    return result, nil
}

// 複数APIから並行取得して整合性チェック
func fetchAccessInfo() (*AccessInfoResult, error) {
    result := &AccessInfoResult{
        Warnings: make([]string, 0),
    }

    // 1. IPv4取得（複数ソースで検証）
    ipv4Results, err := fetchIPv4FromMultipleSources()
    if err != nil {
        return nil, fmt.Errorf("failed to get IPv4: %w", err)
    }

    ipv4, consistent := verifyConsistency(ipv4Results)
    if !consistent {
        return nil, &InconsistentIPError{
            Message: "IPv4 addresses from different providers do not match",
            Results: ipv4Results,
        }
    }
    result.IPv4 = ipv4

    // 2. IPv6取得（オプショナル、失敗してもOK）
    ipv6Results, _ := fetchIPv6FromMultipleSources()
    if len(ipv6Results) > 0 {
        ipv6, _ := verifyConsistency(ipv6Results)
        result.IPv6 = ipv6
    }

    // 3. GeoIP情報取得（複数ソースで検証）
    geoResults, err := fetchGeoIPFromMultipleSources(ipv4)
    if err != nil {
        return nil, fmt.Errorf("failed to get GeoIP info: %w", err)
    }

    geoInfo, geoConsistent := verifyGeoIPConsistency(geoResults)
    if !geoConsistent {
        return nil, &InconsistentGeoIPError{
            Message: "GeoIP information from different providers do not match",
            Results: geoResults,
        }
    }
    result.GeoInfo = geoInfo

    return result, nil
}

type InconsistentIPError struct {
    Message string
    Results map[string]string
}

func (e *InconsistentIPError) Error() string {
    var providers []string
    for provider, ip := range e.Results {
        providers = append(providers, fmt.Sprintf("%s: %s", provider, ip))
    }
    return fmt.Sprintf("%s\nResults:\n  %s", e.Message, strings.Join(providers, "\n  "))
}

type InconsistentGeoIPError struct {
    Message string
    Results map[string]*GeoIPInfo
}

func (e *InconsistentGeoIPError) Error() string {
    var providers []string
    for provider, info := range e.Results {
        providers = append(providers, fmt.Sprintf("%s: %s, %s (%s)",
            provider, info.Country, info.City, info.ASN))
    }
    return fmt.Sprintf("%s\nResults:\n  %s", e.Message, strings.Join(providers, "\n  "))
}
```

### 3.2 並行取得処理

```go
// 複数プロバイダーから並行してIPv4を取得
func fetchIPv4FromMultipleSources() (map[string]string, error) {
    type result struct {
        provider string
        ip       string
        err      error
    }

    results := make(chan result, len(IPProviders))
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // 優先度順にソート
    providers := make([]IPProvider, len(IPProviders))
    copy(providers, IPProviders)
    sort.Slice(providers, func(i, j int) bool {
        return providers[i].Priority < providers[j].Priority
    })

    // 並行取得（最大3つまで）
    for i := 0; i < min(3, len(providers)); i++ {
        provider := providers[i]
        go func(p IPProvider) {
            ip, err := fetchIP(ctx, p.IPv4URL, p.NeedsCurlUA, p.ParseFunc)
            results <- result{provider: p.Name, ip: ip, err: err}
        }(provider)
    }

    // 結果を収集
    ipMap := make(map[string]string)
    for i := 0; i < min(3, len(providers)); i++ {
        res := <-results
        if res.err == nil {
            ipMap[res.provider] = res.ip
        } else {
            log.Printf("Warning: %s failed: %v", res.provider, res.err)
        }
    }

    if len(ipMap) == 0 {
        return nil, errors.New("all IP providers failed")
    }

    return ipMap, nil
}

func fetchIP(ctx context.Context, url string, needsCurlUA bool, parse func([]byte) (string, error)) (string, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return "", err
    }

    if needsCurlUA {
        req.Header.Set("User-Agent", "curl/7.88.1")
    }

    client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }

    return parse(body)
}

// IPv6も同様の実装
func fetchIPv6FromMultipleSources() (map[string]string, error) {
    // IPv4と同じロジックだがIPv6URLを使用
    // 失敗してもエラーを返さない（IPv6は必須ではない）
    // ...
}

// GeoIP情報を複数ソースから取得
func fetchGeoIPFromMultipleSources(ip string) (map[string]*GeoIPInfo, error) {
    type result struct {
        provider string
        info     *GeoIPInfo
        err      error
    }

    results := make(chan result, len(GeoIPProviders))
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    for _, provider := range GeoIPProviders {
        go func(p GeoIPProvider) {
            url := fmt.Sprintf(p.URL, ip)
            info, err := fetchGeoIP(ctx, url, ip, p.ParseFunc)
            results <- result{provider: p.Name, info: info, err: err}
        }(provider)
    }

    geoMap := make(map[string]*GeoIPInfo)
    for i := 0; i < len(GeoIPProviders); i++ {
        res := <-results
        if res.err == nil {
            geoMap[res.provider] = res.info
        } else {
            log.Printf("Warning: %s failed: %v", res.provider, res.err)
        }
    }

    if len(geoMap) == 0 {
        return nil, errors.New("all GeoIP providers failed")
    }

    return geoMap, nil
}

func fetchGeoIP(ctx context.Context, url, ip string, parse func([]byte, string) (*GeoIPInfo, error)) (*GeoIPInfo, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }

    return parse(body, ip)
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}
```

### 3.3 整合性チェック

```go
// IP一致確認
func verifyConsistency(results map[string]string) (string, bool) {
    if len(results) == 0 {
        return "", false
    }

    // 最初の値を基準とする
    var firstIP string
    for _, ip := range results {
        firstIP = ip
        break
    }

    // すべての値が一致するか確認
    for _, ip := range results {
        if ip != firstIP {
            return "", false
        }
    }

    return firstIP, true
}

// GeoIP情報の整合性チェック
func verifyGeoIPConsistency(results map[string]*GeoIPInfo) (*GeoIPInfo, bool) {
    if len(results) == 0 {
        return nil, false
    }

    // 最初の結果を基準とする
    var first *GeoIPInfo
    for _, info := range results {
        first = info
        break
    }

    // 重要なフィールドの一致確認
    for _, info := range results {
        // 国コードは必ず一致すべき
        if info.Country != first.Country {
            return nil, false
        }

        // ASNも一致すべき（ただし形式が違う可能性を考慮）
        if normalizeASN(info.ASN) != normalizeASN(first.ASN) {
            return nil, false
        }
    }

    // 最も詳細な情報を選択（プライオリティ順）
    return selectBestGeoInfo(results), true
}

func normalizeASN(asn string) string {
    // "AS15169" と "15169" を同一視
    asn = strings.TrimPrefix(asn, "AS")
    asn = strings.TrimSpace(asn)
    return asn
}

func selectBestGeoInfo(results map[string]*GeoIPInfo) *GeoIPInfo {
    // 優先度順に選択
    for _, provider := range GeoIPProviders {
        if info, ok := results[provider.Name]; ok {
            return info
        }
    }

    // フォールバック
    for _, info := range results {
        return info
    }
    return nil
}
```

## 4. キャッシュ管理

### 4.1 キャッシュ読み書き

```go
// キャッシュを読み込む
func loadCache() (*CachedAccessInfo, bool) {
    cachePath := getCachePath()

    data, err := os.ReadFile(cachePath)
    if err != nil {
        return nil, false
    }

    var cached CachedAccessInfo
    if err := json.Unmarshal(data, &cached); err != nil {
        return nil, false
    }

    // キャッシュキーが一致するか確認
    currentKey := generateCacheKey()
    if cached.CacheKey != currentKey {
        return nil, false
    }

    // 有効期限チェック
    if time.Now().After(cached.ExpiresAt) {
        return nil, false
    }

    return &cached, true
}

// キャッシュを保存
func saveCache(result *AccessInfoResult) error {
    cacheDir := getCacheDir()
    if err := os.MkdirAll(cacheDir, 0755); err != nil {
        return err
    }

    now := time.Now()
    cached := CachedAccessInfo{
        Data: AccessInfo{
            FromIPv4:  result.IPv4,
            FromIPv6:  result.IPv6,
            Country:   result.GeoInfo.Country,
            City:      result.GeoInfo.City,
            Location:  formatLocation(result.GeoInfo),
            ASN:       result.GeoInfo.ASN,
            ISP:       result.GeoInfo.ISP,
            Timestamp: now,
        },
        CachedAt:  now,
        ExpiresAt: now.Add(CacheValidityDuration),
        CacheKey:  generateCacheKey(),
    }

    data, err := json.MarshalIndent(cached, "", "  ")
    if err != nil {
        return err
    }

    return os.WriteFile(getCachePath(), data, 0644)
}

func formatLocation(geo *GeoIPInfo) string {
    if geo.City != "" && geo.Country != "" {
        return fmt.Sprintf("%s, %s", geo.City, geo.Country)
    }
    if geo.Country != "" {
        return geo.Country
    }
    return "Unknown"
}

func cachedToResult(cached *CachedAccessInfo) *AccessInfoResult {
    return &AccessInfoResult{
        IPv4: cached.Data.FromIPv4,
        IPv6: cached.Data.FromIPv6,
        GeoInfo: &GeoIPInfo{
            IP:      cached.Data.FromIPv4,
            Country: cached.Data.Country,
            City:    cached.Data.City,
            ASN:     cached.Data.ASN,
            ISP:     cached.Data.ISP,
        },
    }
}
```

### 4.2 古いキャッシュの削除

```go
// 古いキャッシュファイルを削除
func CleanOldCache() error {
    cacheDir := getCacheDir()

    // ディレクトリが存在しない場合はスキップ
    if _, err := os.Stat(cacheDir); os.IsNotExist(err) {
        return nil
    }

    // キャッシュファイルを確認
    cachePath := getCachePath()
    data, err := os.ReadFile(cachePath)
    if err != nil {
        if os.IsNotExist(err) {
            return nil
        }
        return err
    }

    var cached CachedAccessInfo
    if err := json.Unmarshal(data, &cached); err != nil {
        // パース失敗 = 破損ファイルなので削除
        return os.Remove(cachePath)
    }

    // 期限切れなら削除
    if time.Now().After(cached.ExpiresAt) {
        return os.Remove(cachePath)
    }

    return nil
}
```

## 5. CLIコマンド追加

### 5.1 キャッシュ管理コマンド

```go
// cmd/cache.go

var cacheCmd = &cobra.Command{
    Use:   "cache",
    Short: "Manage access info cache",
}

var cacheRefreshCmd = &cobra.Command{
    Use:   "refresh",
    Short: "Refresh access info cache",
    Long:  `Fetch current access information and update cache`,
    RunE: func(cmd *cobra.Command, args []string) error {
        fmt.Println("Fetching access information...")

        result, err := utils.GetAccessInfo(true) // force refresh
        if err != nil {
            if inconsistentErr, ok := err.(*utils.InconsistentIPError); ok {
                fmt.Fprintf(os.Stderr, "Error: %s\n\n", inconsistentErr.Message)
                fmt.Fprintln(os.Stderr, "Please manually set access information in config file or use --access-ip flag")
                return err
            }
            return err
        }

        fmt.Println("✓ Access information cached successfully")
        fmt.Printf("  IPv4: %s\n", result.IPv4)
        if result.IPv6 != "" {
            fmt.Printf("  IPv6: %s\n", result.IPv6)
        }
        fmt.Printf("  Location: %s, %s\n", result.GeoInfo.City, result.GeoInfo.Country)
        fmt.Printf("  ASN: %s (%s)\n", result.GeoInfo.ASN, result.GeoInfo.ISP)

        return nil
    },
}

var cacheShowCmd = &cobra.Command{
    Use:   "show",
    Short: "Show cached access info",
    RunE: func(cmd *cobra.Command, args []string) error {
        cached, ok := utils.LoadCache()
        if !ok {
            fmt.Println("No valid cache found")
            return nil
        }

        fmt.Println("Cached Access Information:")
        fmt.Printf("  IPv4: %s\n", cached.Data.FromIPv4)
        if cached.Data.FromIPv6 != "" {
            fmt.Printf("  IPv6: %s\n", cached.Data.FromIPv6)
        }
        fmt.Printf("  Location: %s\n", cached.Data.Location)
        fmt.Printf("  ASN: %s (%s)\n", cached.Data.ASN, cached.Data.ISP)
        fmt.Printf("  Cached at: %s\n", cached.CachedAt.Format(time.RFC3339))
        fmt.Printf("  Expires at: %s\n", cached.ExpiresAt.Format(time.RFC3339))
        fmt.Printf("  Cache key: %s\n", cached.CacheKey)

        return nil
    },
}

var cacheClearCmd = &cobra.Command{
    Use:   "clear",
    Short: "Clear access info cache",
    RunE: func(cmd *cobra.Command, args []string) error {
        if err := utils.CleanOldCache(); err != nil {
            return err
        }
        fmt.Println("✓ Cache cleared")
        return nil
    },
}

func init() {
    cacheCmd.AddCommand(cacheRefreshCmd)
    cacheCmd.AddCommand(cacheShowCmd)
    cacheCmd.AddCommand(cacheClearCmd)
    rootCmd.AddCommand(cacheCmd)
}
```

### 5.2 手動指定オプション追加

```go
// cmd/lite.go に追加

var (
    manualAccessIP   string
    manualAccessIPv6 string
    manualLocation   string
)

func init() {
    liteCmd.Flags().StringVar(&manualAccessIP, "access-ip", "", "Manually specify access IPv4")
    liteCmd.Flags().StringVar(&manualAccessIPv6, "access-ipv6", "", "Manually specify access IPv6")
    liteCmd.Flags().StringVar(&manualLocation, "access-location", "", "Manually specify location")
}

// lite コマンド実行時
func runLite(cmd *cobra.Command, args []string) error {
    var accessInfo *utils.AccessInfoResult
    var err error

    // 手動指定がある場合
    if manualAccessIP != "" {
        accessInfo = &utils.AccessInfoResult{
            IPv4:     manualAccessIP,
            IPv6:     manualAccessIPv6,
            GeoInfo:  &utils.GeoIPInfo{},
        }
        if manualLocation != "" {
            parts := strings.SplitN(manualLocation, ",", 2)
            if len(parts) == 2 {
                accessInfo.GeoInfo.City = strings.TrimSpace(parts[0])
                accessInfo.GeoInfo.Country = strings.TrimSpace(parts[1])
            }
        }
    } else {
        // 自動取得
        accessInfo, err = utils.GetAccessInfo(false)
        if err != nil {
            if _, ok := err.(*utils.InconsistentIPError); ok {
                fmt.Fprintf(os.Stderr, "\nError: %v\n\n", err)
                fmt.Fprintln(os.Stderr, "IP addresses from different providers do not match.")
                fmt.Fprintln(os.Stderr, "This may indicate:")
                fmt.Fprintln(os.Stderr, "  - VPN or proxy in use")
                fmt.Fprintln(os.Stderr, "  - Network configuration changes")
                fmt.Fprintln(os.Stderr, "  - API inconsistencies")
                fmt.Fprintln(os.Stderr, "\nPlease manually specify access information:")
                fmt.Fprintln(os.Stderr, "  down-force lite -c config.yaml --access-ip YOUR_IP --access-location 'City, Country'")
                return err
            }
            return err
        }
    }

    // 以降の処理...
}
```

## 6. 使用例

### 6.1 基本的な使用フロー

```bash
# 初回実行前にキャッシュを作成（推奨）
$ down-force cache refresh
Fetching access information...
✓ Access information cached successfully
  IPv4: 203.0.113.45
  IPv6: 2001:db8::1
  Location: Tokyo, Japan
  ASN: AS2516 (KDDI Corporation)

# キャッシュを確認
$ down-force cache show
Cached Access Information:
  IPv4: 203.0.113.45
  IPv6: 2001:db8::1
  Location: Tokyo, Japan
  ASN: AS2516 (KDDI Corporation)
  Cached at: 2025-12-07T12:00:00Z
  Expires at: 2025-12-07T18:00:00Z
  Cache key: 2025-12-07-12

# 通常実行（キャッシュを自動使用）
$ down-force lite -c evidence.yaml
Using cached access info
...

# 強制リフレッシュ
$ down-force cache refresh

# キャッシュクリア
$ down-force cache clear
```

### 6.2 エラーハンドリング

```bash
# IPが一致しない場合
$ down-force cache refresh
Fetching access information...
Error: IPv4 addresses from different providers do not match
Results:
  ipify: 203.0.113.45
  icanhazip: 203.0.113.46
  ip.me: 203.0.113.45

IP addresses from different providers do not match.
This may indicate:
  - VPN or proxy in use
  - Network configuration changes
  - API inconsistencies

Please manually specify access information:
  down-force lite -c config.yaml --access-ip YOUR_IP --access-location 'City, Country'

# 手動指定で実行
$ down-force lite -c evidence.yaml --access-ip 203.0.113.45 --access-location "Tokyo, Japan"
```

## 7. 設定ファイル更新

```yaml
# ~/.config/down-force/config.yaml

access_info:
  cache_duration: 6h  # 6時間
  timeout: 10s
  max_retries: 3

  # 使用するプロバイダーの優先順位
  ip_providers:
    - ipify
    - icanhazip
    - ip.me

  geoip_providers:
    - ipinfo.io
    - ip-api.com
```