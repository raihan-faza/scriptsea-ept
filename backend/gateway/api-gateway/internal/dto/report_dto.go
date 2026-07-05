package dto

// GenerateReportInput is the HTTP request body for the GenerateReport endpoint.
type GenerateReportInput struct {
	WalletID            string   `json:"wallet_id" binding:"required"`
	DateStart           string   `json:"date_start" binding:"required"`
	DateEnd             string   `json:"date_end" binding:"required"`
	TemplateName        string   `json:"template_name" binding:"required"`
	// KKN P-3 keyword classifiers (optional — only used when template_name == "kkn_p3")
	HonorariumKeywords  []string `json:"honorarium_keywords,omitempty"`
	PengirimanKeywords  []string `json:"pengiriman_keywords,omitempty"`
	PulsaKeywords       []string `json:"pulsa_keywords,omitempty"`
	ReceiptPattern      string   `json:"receipt_pattern,omitempty"`
}

// GenerateReportResponseDTO is the HTTP response for a successfully generated report.
type GenerateReportResponseDTO struct {
	DownloadURL string `json:"download_url"`
	Filename    string `json:"filename"`
	ExpiresAt   string `json:"expires_at"`
}
