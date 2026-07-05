import { Expense, ExpenseCategory, ExpenseItem } from "../../pb/expense.js";

export interface GenerateReportRequest {
  userId: string;
  walletId: string;
  dateStart: string;
  dateEnd: string;
}

export interface GenerateReportResponse {
  downloadUrl: string;
  filename: string;
  expiresAt: string;
}

export interface ReportInterface {
  generateReport(
    request: GenerateReportRequest,
  ): Promise<GenerateReportResponse>;
}

export interface ExpenseRow {
  member: string;
  date: string;
  expense_name: string;
  expense_details: string;
  category: string;
  item_name: string;
  item_quantity: number | string;
  total_price: number;
}


export interface XlsxTemplateData {
  expenses: ExpenseRow[];
  total_price: number;
}

/** A row in one of the KKN P-3 expense category sections */
export interface KknExpenseRow {
  no: number | string;
  tanggal: string;
  uraian: string;
  no_nota: string;
  penerimaan: number | string;
  pengeluaran: number | string;
  jumlah?: number | string;
  saldo: number | string;
}

/** Top-level data object fed into the KKN P-3 xlsx-template */
export interface KknTemplateData {
  initial_balance: number;
  initial_saldo: number;
  buku_kas: KknExpenseRow[];
  honorarium: KknExpenseRow[];
  biaya_pengiriman: KknExpenseRow[];
  biaya_pulsa: KknExpenseRow[];
  biaya_lain_lain: KknExpenseRow[];
  total_honorarium: number;
  total_pengiriman: number;
  total_pulsa: number;
  total_lain_lain: number;
  grand_total: number;
}
