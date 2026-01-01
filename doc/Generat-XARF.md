# XARF生成ロジック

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