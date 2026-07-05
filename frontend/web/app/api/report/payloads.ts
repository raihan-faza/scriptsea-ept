export interface GenerateReportPayload {
  wallet_id: string
  date_start: string
  date_end: string
  template_name: string
  honorarium_keywords?: string[]
  pengiriman_keywords?: string[]
  pulsa_keywords?: string[]
  receipt_pattern?: string
}
