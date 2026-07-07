package domain

import "time"

type JobStatus string

const (
	StatusPending    JobStatus = "pending"
	StatusProcessing JobStatus = "processing"
	StatusCompleted  JobStatus = "completed"
	StatusFailed     JobStatus = "failed"
)

type RenderOptions struct {
	PageSize        string  `json:"page_size"`        // e.g., A4, Letter
	Orientation     string  `json:"orientation"`      // portrait or landscape
	MarginTop       string  `json:"margin_top"`       // e.g., 10mm
	MarginBottom    string  `json:"margin_bottom"`
	MarginLeft      string  `json:"margin_left"`
	MarginRight     string  `json:"margin_right"`
	PrintBackground bool    `json:"print_background"`
	Scale           float64 `json:"scale"`
	HeaderTemplate  string  `json:"header_template"`
	FooterTemplate  string  `json:"footer_template"`
}

type SourceType string

const (
	SourceHTMLString SourceType = "html_string"
	SourceHTMLFile   SourceType = "html_file"
	SourceZIPProject SourceType = "zip_project"
)

type PdfJob struct {
	ID            string        `json:"id"`
	Status        JobStatus     `json:"status"`
	SourceType    SourceType    `json:"source_type"`
	SourceContent []byte        `json:"-"` // raw html string or raw zip bytes
	Options       RenderOptions `json:"options"`
	APIKey        string        `json:"api_key,omitempty"`
	OutputURL     string        `json:"output_url,omitempty"`
	ErrorMessage  string        `json:"error_message,omitempty"`
	WebhookURL    string        `json:"webhook_url,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type ApiKey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	KeyHash    string     `json:"-"`
	Tier       string     `json:"tier"`
	Status     string     `json:"status"`
	ExpiresAt  time.Time  `json:"expires_at"`
	Scopes     string     `json:"scopes"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}
