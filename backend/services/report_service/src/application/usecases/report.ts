import XlsxTemplate from "xlsx-template";
import { join } from "path";
import { readFileSync } from "fs";
import {
  S3Client,
  GetObjectCommand,
  PutObjectCommand,
  DeleteObjectCommand,
} from "@aws-sdk/client-s3";
import { getSignedUrl } from "@aws-sdk/s3-request-presigner";
import {
  GenerateReportRequest,
  GenerateReportResponse,
  UploadTemplateRequest,
  UploadTemplateResponse,
  DeleteTemplateRequest,
  DeleteTemplateResponse,
  ListTemplatesRequest,
  ListTemplatesResponse,
  TemplateInfo,
} from "../../../pb/report.js";

const s3 = new S3Client({
  endpoint: process.env.STORAGE_ENDPOINT,
  region: process.env.STORAGE_REGION,
  credentials: {
    accessKeyId: process.env.STORAGE_ACCESS_KEY!,
    secretAccessKey: process.env.STORAGE_SECRET_KEY!,
  },
  forcePathStyle: true,
});

import {
  Expense,
  ExpenseServiceClient,
  ExpenseCategory,
  ExpenseItem,
  GetAllExpensesByWalletIdRequest,
  GetAllExpensesResponse,
  GetAllExpensesCategoryRequest,
  GetAllExpensesCategoryResponse,
} from "../../../pb/expense.js";
import {
  UserServiceClient,
  GetUserRequest,
  GetUserResponse,
} from "../../../pb/user.js";
import { WalletServiceClient } from "../../../pb/wallet.js";
import {
  type ExpenseRow,
  type XlsxTemplateData,
  type KknExpenseRow,
  type KknTemplateData,
} from "../../interfaces/report_interface.js";
import { promisify } from "util";
import { Metadata } from "@grpc/grpc-js";

const BUCKET = process.env.STORAGE_BUCKET!;
const fallbackCategories: ExpenseCategory[] = [
  { id: 1, name: "Food & Groceries", description: "Food & Groceries", userId: "" },
  { id: 2, name: "Transportation", description: "Transportation", userId: "" },
  { id: 3, name: "Utilities", description: "Utilities", userId: "" },
  { id: 4, name: "Entertainment", description: "Entertainment", userId: "" },
  { id: 5, name: "Health", description: "Health", userId: "" },
  { id: 6, name: "Shopping", description: "Shopping", userId: "" },
  { id: 7, name: "Other", description: "Other", userId: "" },
];
type GetAllExpensesFn = (
  req: GetAllExpensesByWalletIdRequest,
) => Promise<GetAllExpensesResponse>;

type GetAllExpenseCateogoriesFn = (
  req: GetAllExpensesCategoryRequest,
) => Promise<GetAllExpensesCategoryResponse>;

type GetUserFn = (req: GetUserRequest) => Promise<GetUserResponse>;

export function buildTemplateData(
  expenses: Expense[],
  categories: ExpenseCategory[],
  memberName: string,
): XlsxTemplateData {
  let grandTotal = 0;

  const categoryMap = new Map<number, ExpenseCategory>(
    categories.length > 0 ? categories.map((c) => [c.id, c]) : fallbackCategories.map((c) => [c.id, c]),
  );

  const rows: ExpenseRow[] = expenses.flatMap((expense) => {
    grandTotal += Number(expense.amount);

    const categoryName =
      categoryMap.get(expense.categoryId)?.name ?? String(expense.categoryId);

    const base = {
      member: memberName,
      date: expense.date,
      expense_name: expense.expenseName,
      expense_details: expense.expenseDetails,
      category: categoryName,
    };

    const amount = Number(expense.amount);
    const items = expense.expenseItems ?? [];

    if (items.length === 0) {
      return [{ ...base, item_name: "", item_quantity: 0, total_price: amount }];
    }

    const realItems = items.filter(
      (it) => it.itemName?.trim() || Number(it.totalPrice) > 0 || Number(it.itemQuantity) > 0,
    );
    const realSum = realItems.reduce((sum, it) => sum + Number(it.totalPrice), 0);
    const remainder = amount - realSum;

    const rows = realItems.map((item: ExpenseItem) => ({
      ...base,
      item_name: item.itemName ?? "",
      item_quantity: Number(item.itemQuantity),
      total_price: Number(item.totalPrice),
    }));

    const hasGhosts = items.length > realItems.length;
    if (hasGhosts && remainder > 0) {
      rows.push({ ...base, item_name: "", item_quantity: 0, total_price: remainder });
    }

    return rows;
  });

  return {
    expenses: rows,
    total_price: grandTotal,
  };
}

export const DEFAULT_HONORARIUM_KEYWORDS = ["honorarium", "honor"];
export const DEFAULT_PENGIRIMAN_KEYWORDS = ["pengiriman", "kirim", "ekspedisi", "ongkir", "ongkos kirim"];
export const DEFAULT_PULSA_KEYWORDS = ["pulsa", "kuota", "internet", "data"];

function matchesKeywords(text: string, keywords: string[]): boolean {
  const lower = text.toLowerCase();
  return keywords.some((kw) => lower.includes(kw.toLowerCase()));
}

function formatIndonesianDate(dateStr: string): string {
  if (!dateStr) return "";
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return dateStr;
  const months = ["Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"];
  return `${d.getDate()} ${months[d.getMonth()]} ${d.getFullYear()}`;
}

export function buildKknTemplateData(
  expenses: Expense[],
  honorariumKeywords: string[],
  pengirimanKeywords: string[],
  pulsaKeywords: string[],
  receiptPattern: string,
  initialSaldo: number,
): KknTemplateData {
  const honorarium: Expense[] = [];
  const biaya_pengiriman: Expense[] = [];
  const biaya_pulsa: Expense[] = [];
  const biaya_lain_lain: Expense[] = [];

  // Group all expenses first
  for (const exp of expenses) {
    const searchText = `${exp?.expenseName ?? ""} ${exp?.expenseDetails ?? ""}`;
    if (matchesKeywords(searchText, honorariumKeywords)) {
      honorarium.push(exp);
    } else if (matchesKeywords(searchText, pengirimanKeywords)) {
      biaya_pengiriman.push(exp);
    } else if (matchesKeywords(searchText, pulsaKeywords)) {
      biaya_pulsa.push(exp);
    } else {
      biaya_lain_lain.push(exp);
    }
  }

  // Sort each group internally by date
  const sortByDate = (a: Expense, b: Expense) => {
    return new Date(a.date ?? "").getTime() - new Date(b.date ?? "").getTime();
  };

  honorarium.sort(sortByDate);
  biaya_pengiriman.sort(sortByDate);
  biaya_pulsa.sort(sortByDate);
  biaya_lain_lain.sort(sortByDate);

  // Maintain global counters for sequential Saldo and No
  let currentSaldo = initialSaldo;
  let noCounter = 2; // Row 1 is reserved for initial Penerimaan in the template
  let notaCounter = 1;

  const buku_kas: KknExpenseRow[] = [];
  let total_honorarium = 0;
  let total_pengiriman = 0;
  let total_pulsa = 0;
  let total_lain_lain = 0;

  const processCategory = (categoryExpenses: Expense[], outArray: KknExpenseRow[], addTotal: (num: number) => void) => {
    if (categoryExpenses.length === 0) {
      // Dummy row for empty category so the template header isn't stranded
      outArray.push({
        no: "",
        tanggal: "",
        uraian: "",
        no_nota: "",
        penerimaan: "",
        pengeluaran: "",
        jumlah: "",
        saldo: currentSaldo, // Carry over the balance so it doesn't look wrong
      });
      return;
    }

    for (const exp of categoryExpenses) {
      console.log("expenseAmountBeforeFormat", exp.amount);
      const pengeluaran = Number(exp.amount) || 0;
      console.log("expenseAmountAfterFormat", pengeluaran);
      currentSaldo -= pengeluaran;
      addTotal(pengeluaran);

      const row: KknExpenseRow = {
        no: noCounter++,
        tanggal: formatIndonesianDate(exp.date ?? ""),
        uraian: exp.expenseName ?? "",
        no_nota: receiptPattern ? `${receiptPattern}-${notaCounter.toString().padStart(3, '0')}` : "-",
        penerimaan: "-", // Expenses always have "-" in Penerimaan
        pengeluaran,
        jumlah: pengeluaran, // Fallback in case template still uses ${jumlah}
        saldo: currentSaldo,
      };

      outArray.push(row);
      buku_kas.push(row);
      notaCounter++;
    }
  };

  const honorariumOut: KknExpenseRow[] = [];
  const pengirimanOut: KknExpenseRow[] = [];
  const pulsaOut: KknExpenseRow[] = [];
  const lainLainOut: KknExpenseRow[] = [];

  // Process in the EXACT order they appear in the template to ensure monotonic counters
  processCategory(honorarium, honorariumOut, (val) => total_honorarium += val);
  processCategory(biaya_pengiriman, pengirimanOut, (val) => total_pengiriman += val);
  processCategory(biaya_pulsa, pulsaOut, (val) => total_pulsa += val);
  processCategory(biaya_lain_lain, lainLainOut, (val) => total_lain_lain += val);

  return {
    buku_kas,
    honorarium: honorariumOut,
    biaya_pengiriman: pengirimanOut,
    biaya_pulsa: pulsaOut,
    biaya_lain_lain: lainLainOut,
    total_honorarium,
    total_pengiriman,
    total_pulsa,
    total_lain_lain,
    grand_total: total_honorarium + total_pengiriman + total_pulsa + total_lain_lain,
  };
}

export class ReportUsecase {
  constructor(
    private expenseGrpcClient: ExpenseServiceClient,
    private userGrpcClient: UserServiceClient,
    private walletGrpcClient: WalletServiceClient,
  ) {
    this.ensureDefaultTemplate();
    this.ensureKknP3Template();
  }

  private ensureDefaultTemplate = async () => {
    try {
      const filePathCombined = join(process.cwd(), "test_template_works_latest.xlsx");
      const fileBuffer = readFileSync(filePathCombined);
      await s3.send(
        new PutObjectCommand({
          Bucket: BUCKET,
          Key: `templates/test_template.xlsx`,
          Body: fileBuffer,
          ContentType:
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        })
      );
      console.log("Uploaded test_template_works_latest.xlsx to S3 as templates/test_template.xlsx");
    } catch (err) {
      console.error("Failed to upload default template to S3:", err);
    }
  };

  private ensureKknP3Template = async () => {
    try {
      const filePath = join(process.cwd(), "kkn_p3_template.xlsx");
      const fileBuffer = readFileSync(filePath);
      await s3.send(
        new PutObjectCommand({
          Bucket: BUCKET,
          Key: `templates/kkn_p3.xlsx`,
          Body: fileBuffer,
          ContentType:
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        })
      );
      console.log("Uploaded kkn_p3_template.xlsx to S3 as templates/kkn_p3.xlsx");
    } catch (err) {
      console.error("Failed to upload KKN P-3 template to S3 (file may not exist yet):", err);
    }
  };

  generateReport = async (
    request: GenerateReportRequest,
  ): Promise<GenerateReportResponse> => {
    const isKknP3 = request.templateName === "kkn_p3";

    // 1. Fetch the template from object storage
    let templateKey = `templates/test_template.xlsx`;
    if (isKknP3) {
      templateKey = `templates/kkn_p3.xlsx`;
    } else if (request.templateName && request.templateName !== "default" && request.templateName !== "test_template") {
      templateKey = `templates/${request.walletId}/${request.templateName}.xlsx`;
    }
    const templateObject = await s3.send(
      new GetObjectCommand({
        Bucket: BUCKET,
        Key: templateKey,
      }),
    );
    const templateBuffer = Buffer.from(
      await templateObject.Body!.transformToByteArray(),
    );

    // 2. Fetch expense data via gRPC
    const metadata = new Metadata();
    metadata.set("user_id", request.userId);
    const expensesResponse = await this.getAllExpensesByWalletId(
      { walletId: request.walletId },
      metadata,
    );
    const allExpenses: Expense[] = expensesResponse.expenses;

    const walletResponse = await this.getWallet({ walletId: request.walletId }, metadata);
    const wallet = walletResponse.wallet;

    // Reverse math to get Penerimaan (Initial Budget)
    let totalAllExpenses = 0;
    for (const exp of allExpenses) {
      totalAllExpenses += Number(exp.amount);
    }
    const initialProjectBudget = Number(wallet.totalBalance) + totalAllExpenses;

    // Filter expenses by date_start and date_end
    const startDate = new Date(request.dateStart);
    const endDate = new Date(request.dateEnd);
    endDate.setHours(23, 59, 59, 999);

    let expensesBeforeStart = 0;
    const filteredExpenses: Expense[] = [];

    for (const exp of allExpenses) {
      const expDate = new Date(exp.date ?? "");
      if (expDate < startDate) {
        expensesBeforeStart += Number(exp.amount);
      } else if (expDate >= startDate && expDate <= endDate) {
        filteredExpenses.push(exp);
      }
    }

    const initialSaldoForReport = initialProjectBudget - expensesBeforeStart;

    // 3. Build template data and fill the correct sheet
    const template = new XlsxTemplate(templateBuffer);

    if (isKknP3) {
      const honorariumKw = request.honorariumKeywords?.length
        ? request.honorariumKeywords
        : DEFAULT_HONORARIUM_KEYWORDS;
      const pengirimanKw = request.pengirimanKeywords?.length
        ? request.pengirimanKeywords
        : DEFAULT_PENGIRIMAN_KEYWORDS;
      const pulsaKw = request.pulsaKeywords?.length
        ? request.pulsaKeywords
        : DEFAULT_PULSA_KEYWORDS;
      const receiptPattern = request.receiptPattern ?? "";

      const kknData = buildKknTemplateData(
        filteredExpenses,
        honorariumKw,
        pengirimanKw,
        pulsaKw,
        receiptPattern,
        initialSaldoForReport
      );
      console.dir(kknData, { depth: null, colors: true });
      template.substitute("Sheet1", kknData);
    } else {
      const categoriesResponse = await this.getAllCategories({ userId: request.userId }, metadata);
      const categories: ExpenseCategory[] = categoriesResponse.expenseCategories;
      const memberName = await this.getMemberName(request.userId);
      const data = buildTemplateData(filteredExpenses, categories, memberName);
      console.dir(data, { depth: null, colors: true });
      template.substitute("Sheet1", data);
    }

    // 4. Generate output buffer
    const output = template.generate({ type: "nodebuffer" }) as Buffer;

    // 5. Upload generated report to object storage
    const reportKey = `reports/${request.walletId}/${request.userId}_${Date.now()}.xlsx`;
    await s3.send(
      new PutObjectCommand({
        Bucket: BUCKET,
        Key: reportKey,
        Body: output,
        ContentType:
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      }),
    );

    // 6. Generate a pre-signed download URL (expires in 1 hour)
    const expiresIn = 3600;
    const downloadUrl = await getSignedUrl(
      s3,
      new GetObjectCommand({ Bucket: BUCKET, Key: reportKey }),
      { expiresIn },
    );

    const filename = `expense-report-${request.dateStart}-${request.dateEnd}.xlsx`;

    return {
      downloadUrl,
      filename,
      expiresAt: new Date(Date.now() + expiresIn * 1000).toISOString(),
    };
  };

  private getAllExpensesByWalletId(
    request: GetAllExpensesByWalletIdRequest,
    metadata: Metadata,
  ): Promise<GetAllExpensesResponse> {
    return new Promise((resolve, reject) => {
      this.expenseGrpcClient.getAllExpensesByWalletId(
        request,
        metadata,
        (error, response) => {
          if (error) return reject(error);
          resolve(response);
        },
      );
    });
  }

  private getWallet(
    request: { walletId: string },
    metadata: Metadata,
  ): Promise<any> {
    return new Promise((resolve, reject) => {
      this.walletGrpcClient.getWallet(
        request,
        metadata,
        (error: any, response: any) => {
          if (error) return reject(error);
          resolve(response);
        },
      );
    });
  }

  private getAllCategories(
    request: any,
    metadata: Metadata,
  ): Promise<any> {
    return new Promise((resolve, reject) => {
      this.expenseGrpcClient.getAllExpensesCategory(
        request,
        metadata,
        (err: any, res: any) => {
          if (err) return reject(err);
          resolve(res);
        },
      );
    });
  }

  private getUser(request: any, metadata: Metadata): Promise<any> {
    return new Promise((resolve, reject) => {
      this.userGrpcClient.getUser(
        request,
        metadata,
        (err: any, res: any) => {
          if (err) return reject(err);
          resolve(res);
        },
      );
    });
  }


  private fetchExpenseData = async (
    walletId: string,
    userId: string,
    dateStart: string,
    dateEnd: string,
  ): Promise<XlsxTemplateData> => {
    const metadata = new Metadata();
    metadata.set("user_id", userId);

    const expensesResponse = await this.getAllExpensesByWalletId(
      {
        walletId,
      },
      metadata,
    );

    const expenses: Expense[] = expensesResponse.expenses;
    console.log("expenses: ", expenses)
    const categoriesResponse = await this.getAllCategories(
      {
        userId,
      },
      metadata,
    );

    const categories: ExpenseCategory[] = categoriesResponse.expenseCategories;
    console.log("categories:", categories)
    const memberName = await this.getMemberName(userId);

    // const getAllExpenses = promisify(
    //   this.expenseGrpcClient.getAllExpenses.bind(this.expenseGrpcClient),
    // ) as unknown as GetAllExpensesFn;

    // const expenses: Expense[] = (
    //   await getAllExpenses({
    //     userId: userId,
    //     walletId: walletId,
    //   }, metadata)
    // ).expenses;

    // const getAllCategories = promisify(
    //   this.expenseGrpcClient.getAllExpensesCategory.bind(
    //     this.expenseGrpcClient,
    //   ),
    // ) as unknown as GetAllExpenseCateogoriesFn;

    // const categories: ExpenseCategory[] = (
    //   await getAllCategories({
    //     userId: userId,
    //   })
    // ).expenseCategories;

    // const memberName = await this.getMemberName(userId);

    return buildTemplateData(expenses, categories, memberName);
  };

  /** Resolves the user's display name via the user service gRPC call. */
  private getMemberName = async (userId: string): Promise<string> => {
    const metadata = new Metadata();
    metadata.set("user_id", userId);
    // const getUser = promisify(
    //   this.userGrpcClient.getUser.bind(this.userGrpcClient),
    // ) as unknown as GetUserFn;

    // const response = await getUser({ userId });
    const memberResponses = await this.getUser({ userId }, metadata);
    const user = memberResponses.user;
    if (!user) {
      return userId;
    }

    const fullName = [user.firstName, user.lastName]
      .filter(Boolean)
      .join(" ")
      .trim();

    // Prefer firstName + lastName; fall back to `username`; last resort: userId
    return fullName || user.username || userId;
  };

  private getMetadataList = async (walletId: string): Promise<TemplateInfo[]> => {
    try {
      const response = await s3.send(
        new GetObjectCommand({
          Bucket: BUCKET,
          Key: `templates/${walletId}/metadata.json`,
        })
      );
      const content = await response.Body!.transformToString();
      return JSON.parse(content);
    } catch (e: any) {
      if (e.name === "NoSuchKey") {
        return [];
      }
      console.error("Error reading metadata list:", e);
      return [];
    }
  };

  private saveMetadataList = async (walletId: string, list: TemplateInfo[]): Promise<void> => {
    await s3.send(
      new PutObjectCommand({
        Bucket: BUCKET,
        Key: `templates/${walletId}/metadata.json`,
        Body: JSON.stringify(list),
        ContentType: "application/json",
      })
    );
  };

  uploadTemplate = async (
    request: UploadTemplateRequest,
  ): Promise<UploadTemplateResponse> => {
    if (!request.walletId || !request.templateName || !request.fileContent) {
      throw new Error("Missing required parameters for upload");
    }

    const templateKey = `templates/${request.walletId}/${request.templateName}.xlsx`;
    await s3.send(
      new PutObjectCommand({
        Bucket: BUCKET,
        Key: templateKey,
        Body: Buffer.from(request.fileContent),
        ContentType:
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      })
    );

    const list = await this.getMetadataList(request.walletId);
    const existingIndex = list.findIndex(t => t.templateName === request.templateName);
    const item = {
      templateName: request.templateName,
      description: request.description || "Custom template",
    };
    if (existingIndex > -1) {
      list[existingIndex] = item;
    } else {
      list.push(item);
    }
    await this.saveMetadataList(request.walletId, list);

    return {
      templateName: request.templateName,
      status: "success",
    };
  };

  deleteTemplate = async (
    request: DeleteTemplateRequest,
  ): Promise<DeleteTemplateResponse> => {
    if (!request.walletId || !request.templateName) {
      throw new Error("Missing required parameters for delete");
    }

    const templateKey = `templates/${request.walletId}/${request.templateName}.xlsx`;
    try {
      await s3.send(
        new DeleteObjectCommand({
          Bucket: BUCKET,
          Key: templateKey,
        })
      );
    } catch (e) {
      console.warn("Template file not found or couldn't be deleted:", e);
    }

    const list = await this.getMetadataList(request.walletId);
    const updated = list.filter(t => t.templateName !== request.templateName);
    await this.saveMetadataList(request.walletId, updated);

    return {
      status: "success",
    };
  };

  listTemplates = async (
    request: ListTemplatesRequest,
  ): Promise<ListTemplatesResponse> => {
    if (!request.walletId) {
      throw new Error("Missing wallet_id for list templates");
    }
    const templates = await this.getMetadataList(request.walletId);
    return {
      templates,
    };
  };
}