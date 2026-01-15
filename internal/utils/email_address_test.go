/*
Copyright © 2025 canaria-computer
*/
package utils

import (
	"testing"
)

func TestNewPlaceholderContextFromReportDir(t *testing.T) {
	tests := []struct {
		name         string
		reportDir    string
		wantReportID string
		wantErr      bool
	}{
		{
			name:         "valid Base58 report directory",
			reportDir:    "report-MjAyNjAxMDgtMTc0NTQ0",
			wantReportID: "MjAyNjAxMDgtMTc0NTQ0",
			wantErr:      false,
		},
		{
			name:         "valid Base58 with full path",
			reportDir:    "/path/to/report-MjAyNjAxMDgtMTc0NTQ0",
			wantReportID: "MjAyNjAxMDgtMTc0NTQ0",
			wantErr:      false,
		},
		{
			name:         "valid custom report ID with prefix",
			reportDir:    "report-custom-id-123",
			wantReportID: "custom-id-123",
			wantErr:      false,
		},
		{
			name:         "custom report ID without prefix",
			reportDir:    "custom-id-456",
			wantReportID: "custom-id-456",
			wantErr:      false,
		},
		{
			name:      "invalid format - empty report ID with prefix only",
			reportDir: "report-",
			wantErr:   true,
		},
		{
			name:         "directory without prefix is valid",
			reportDir:    "some-other-directory",
			wantReportID: "some-other-directory",
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, err := NewPlaceholderContextFromReportDir(tt.reportDir)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewPlaceholderContextFromReportDir() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if ctx.ReportID != tt.wantReportID {
					t.Errorf("ReportID = %v, want %v", ctx.ReportID, tt.wantReportID)
				}
			}
		})
	}
}

func TestExpandPlaceholders(t *testing.T) {
	ctx := &PlaceholderContext{
		ReportID: "MjAyNjAxMDgtMTc0NTQ0",
	}

	tests := []struct {
		name     string
		template string
		ctx      *PlaceholderContext
		want     string
	}{
		{
			name:     "expand report_id",
			template: "abuse+{report_id}@example.com",
			ctx:      ctx,
			want:     "abuse+MjAyNjAxMDgtMTc0NTQ0@example.com",
		},
		{
			name:     "case insensitive - uppercase",
			template: "abuse+{REPORT_ID}@example.com",
			ctx:      ctx,
			want:     "abuse+MjAyNjAxMDgtMTc0NTQ0@example.com",
		},
		{
			name:     "case insensitive - mixed case",
			template: "abuse+{Report_ID}@example.com",
			ctx:      ctx,
			want:     "abuse+MjAyNjAxMDgtMTc0NTQ0@example.com",
		},
		{
			name:     "no placeholders",
			template: "abuse@example.com",
			ctx:      ctx,
			want:     "abuse@example.com",
		},
		{
			name:     "nil context",
			template: "abuse+{report_id}@example.com",
			ctx:      nil,
			want:     "abuse+{report_id}@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExpandPlaceholders(tt.template, tt.ctx)
			if got != tt.want {
				t.Errorf("ExpandPlaceholders() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateEmailAddress(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{
			name:    "valid email",
			email:   "abuse@example.com",
			wantErr: false,
		},
		{
			name:    "valid email with plus addressing",
			email:   "abuse+report-20240101@example.com",
			wantErr: false,
		},
		{
			name:    "empty email",
			email:   "",
			wantErr: true,
		},
		{
			name:    "unresolved placeholder",
			email:   "abuse+{report_id}@example.com",
			wantErr: true,
		},
		{
			name:    "invalid format - no @",
			email:   "invalid-email",
			wantErr: true,
		},
		{
			name:    "invalid format - multiple @",
			email:   "user@@example.com",
			wantErr: true,
		},
		{
			name:    "control characters",
			email:   "abuse\x00@example.com",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEmailAddress(tt.email)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEmailAddress() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestExpandAndValidateEmailAddress(t *testing.T) {
	ctx := &PlaceholderContext{
		ReportID: "MjAyNjAxMDgtMTc0NTQ0",
	}

	tests := []struct {
		name     string
		template string
		ctx      *PlaceholderContext
		want     string
		wantErr  bool
	}{
		{
			name:     "valid template with placeholder",
			template: "abuse+{report_id}@example.com",
			ctx:      ctx,
			want:     "abuse+MjAyNjAxMDgtMTc0NTQ0@example.com",
			wantErr:  false,
		},
		{
			name:     "valid template without placeholder",
			template: "abuse@example.com",
			ctx:      ctx,
			want:     "abuse@example.com",
			wantErr:  false,
		},
		{
			name:     "invalid after expansion",
			template: "{report_id}",
			ctx:      ctx,
			want:     "",
			wantErr:  true,
		},
		{
			name:     "nil context with placeholder",
			template: "abuse+{report_id}@example.com",
			ctx:      nil,
			want:     "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandAndValidateEmailAddress(tt.template, tt.ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("ExpandAndValidateEmailAddress() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ExpandAndValidateEmailAddress() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateEmailAddressTemplate(t *testing.T) {
	tests := []struct {
		name     string
		template string
		wantErr  bool
	}{
		{
			name:     "valid template with report_id",
			template: "abuse+{report_id}@example.com",
			wantErr:  false,
		},
		{
			name:     "valid template without placeholders",
			template: "abuse@example.com",
			wantErr:  false,
		},
		{
			name:     "invalid placeholder",
			template: "abuse+{invalid}@example.com",
			wantErr:  true,
		},
		{
			name:     "empty template",
			template: "",
			wantErr:  true,
		},
		{
			name:     "invalid email structure",
			template: "invalid-email",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEmailAddressTemplate(tt.template)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEmailAddressTemplate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
