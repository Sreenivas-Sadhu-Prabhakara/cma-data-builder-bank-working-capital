package cma

// This file is the ONE place the CMA layout lives: every line the operator
// types and every row of every form, in order, with its wording.
//
// It is this tool's own working layout. It follows the six-form arrangement
// banks commonly use (operating statement, analysis of balance sheet,
// comparative current assets and liabilities, the working-capital
// assessment, fund flow, ratios), but the exact form prescribed by any bank
// was not verified against a published source. Check it against your bank's
// current template before you file. LayoutNotice is printed on every screen
// and every export.

// LayoutNotice is the one sentence every output carries.
const LayoutNotice = "Layout: this tool's own working layout in the usual CMA arrangement, not a bank's prescribed form. Check it against your bank's current CMA template before you submit it."

// Input sections.
const (
	SecOperating = "operating"
	SecLiab      = "liabilities"
	SecAssets    = "assets"
)

// Input is one line the operator types for each year.
type Input struct {
	Key       string `json:"key"`
	Section   string `json:"section"`
	Group     string `json:"group"`
	Label     string `json:"label"`
	Hint      string `json:"hint,omitempty"`
	AllowNeg  bool   `json:"allowNegative,omitempty"`
	FirstOnly bool   `json:"firstYearOnly,omitempty"` // used only in the earliest year; later years take the previous closing figure
}

// Inputs, in the order the entry screen shows them.
var Inputs = []Input{
	{Key: "sales_dom", Section: SecOperating, Group: "Sales", Label: "Domestic sales"},
	{Key: "sales_exp", Section: SecOperating, Group: "Sales", Label: "Export sales"},
	{Key: "duties", Section: SecOperating, Group: "Sales", Label: "Less: duties and taxes included in the sales above", Hint: "only if your books show sales with GST or other duties in them"},
	{Key: "rm", Section: SecOperating, Group: "Cost of sales", Label: "Raw materials consumed", Hint: "a trader: purchases of goods for resale"},
	{Key: "spares", Section: SecOperating, Group: "Cost of sales", Label: "Other spares consumed"},
	{Key: "power", Section: SecOperating, Group: "Cost of sales", Label: "Power and fuel"},
	{Key: "labour", Section: SecOperating, Group: "Cost of sales", Label: "Direct labour"},
	{Key: "mfg_other", Section: SecOperating, Group: "Cost of sales", Label: "Other manufacturing expenses"},
	{Key: "dep", Section: SecOperating, Group: "Cost of sales", Label: "Depreciation"},
	{Key: "open_rm", Section: SecOperating, Group: "Opening stocks (earliest year only)", Label: "Opening stock of raw materials", FirstOnly: true, Hint: "later years take the previous year's closing stock"},
	{Key: "open_sip", Section: SecOperating, Group: "Opening stocks (earliest year only)", Label: "Opening stock in process", FirstOnly: true, Hint: "later years take the previous year's closing stock"},
	{Key: "open_fg", Section: SecOperating, Group: "Opening stocks (earliest year only)", Label: "Opening stock of finished goods", FirstOnly: true, Hint: "later years take the previous year's closing stock"},
	{Key: "sga", Section: SecOperating, Group: "Expenses below cost of sales", Label: "Selling, general and administrative expenses"},
	{Key: "int_wc", Section: SecOperating, Group: "Expenses below cost of sales", Label: "Interest on working-capital and other borrowings"},
	{Key: "int_tl", Section: SecOperating, Group: "Expenses below cost of sales", Label: "Interest on term loans"},
	{Key: "oth_inc", Section: SecOperating, Group: "Non-operating items and tax", Label: "Other non-operating income"},
	{Key: "oth_exp", Section: SecOperating, Group: "Non-operating items and tax", Label: "Other non-operating expenses"},
	{Key: "tax", Section: SecOperating, Group: "Non-operating items and tax", Label: "Provision for taxes"},
	{Key: "div", Section: SecOperating, Group: "Non-operating items and tax", Label: "Dividend paid"},
	{Key: "tl_repay", Section: SecOperating, Group: "Debt service", Label: "Term-loan principal repayable during this year", Hint: "for the DSCR; usually last year's 'instalments due within one year'"},

	{Key: "bank_wc", Section: SecLiab, Group: "Current liabilities", Label: "Short-term borrowings from banks (CC, OD, WCDL, bills discounted)"},
	{Key: "st_other", Section: SecLiab, Group: "Current liabilities", Label: "Short-term borrowings from others"},
	{Key: "creditors", Section: SecLiab, Group: "Current liabilities", Label: "Sundry creditors for purchases"},
	{Key: "adv_cust", Section: SecLiab, Group: "Current liabilities", Label: "Advances from customers"},
	{Key: "prov_tax", Section: SecLiab, Group: "Current liabilities", Label: "Provision for taxation"},
	{Key: "div_pay", Section: SecLiab, Group: "Current liabilities", Label: "Dividend payable"},
	{Key: "statutory", Section: SecLiab, Group: "Current liabilities", Label: "Other statutory liabilities due within one year"},
	{Key: "tl_current", Section: SecLiab, Group: "Current liabilities", Label: "Instalments of term loans, deferred credits and deposits due within one year"},
	{Key: "ocl_other", Section: SecLiab, Group: "Current liabilities", Label: "Other current liabilities and provisions"},
	{Key: "debentures", Section: SecLiab, Group: "Term liabilities", Label: "Debentures not maturing within one year"},
	{Key: "pref", Section: SecLiab, Group: "Term liabilities", Label: "Preference shares redeemable after one year"},
	{Key: "tl", Section: SecLiab, Group: "Term liabilities", Label: "Term loans, excluding instalments due within one year"},
	{Key: "dpc", Section: SecLiab, Group: "Term liabilities", Label: "Deferred payment credits"},
	{Key: "deposits", Section: SecLiab, Group: "Term liabilities", Label: "Term deposits repayable after one year"},
	{Key: "promoter", Section: SecLiab, Group: "Term liabilities", Label: "Unsecured loans from promoters, partners or relatives"},
	{Key: "tl_other", Section: SecLiab, Group: "Term liabilities", Label: "Other term liabilities"},
	{Key: "capital", Section: SecLiab, Group: "Net worth", Label: "Share capital, or proprietor's or partners' capital"},
	{Key: "gen_res", Section: SecLiab, Group: "Net worth", Label: "General reserve"},
	{Key: "reval", Section: SecLiab, Group: "Net worth", Label: "Revaluation reserve"},
	{Key: "oth_res", Section: SecLiab, Group: "Net worth", Label: "Other reserves (excluding provisions)"},
	{Key: "pl_surplus", Section: SecLiab, Group: "Net worth", Label: "Surplus (+) or deficit (-) in profit and loss account", AllowNeg: true},

	{Key: "cash", Section: SecAssets, Group: "Current assets", Label: "Cash and bank balances"},
	{Key: "inv_st", Section: SecAssets, Group: "Current assets", Label: "Investments other than long-term (government securities, bank deposits)"},
	{Key: "recv_dom", Section: SecAssets, Group: "Current assets", Label: "Domestic receivables up to six months (including bills purchased or discounted)"},
	{Key: "recv_exp", Section: SecAssets, Group: "Current assets", Label: "Export receivables"},
	{Key: "def_recv_cur", Section: SecAssets, Group: "Current assets", Label: "Instalments of deferred receivables due within one year"},
	{Key: "stock_rm", Section: SecAssets, Group: "Current assets", Label: "Inventory: raw materials"},
	{Key: "stock_sip", Section: SecAssets, Group: "Current assets", Label: "Inventory: stock in process"},
	{Key: "stock_fg", Section: SecAssets, Group: "Current assets", Label: "Inventory: finished goods", Hint: "a trader: stock of goods for resale"},
	{Key: "stock_spares", Section: SecAssets, Group: "Current assets", Label: "Inventory: other consumable spares"},
	{Key: "adv_supp", Section: SecAssets, Group: "Current assets", Label: "Advances to suppliers of raw materials and spares"},
	{Key: "adv_tax", Section: SecAssets, Group: "Current assets", Label: "Advance payment of taxes"},
	{Key: "ca_other", Section: SecAssets, Group: "Current assets", Label: "Other current assets"},
	{Key: "gross_block", Section: SecAssets, Group: "Fixed assets", Label: "Gross block"},
	{Key: "acc_dep", Section: SecAssets, Group: "Fixed assets", Label: "Accumulated depreciation to date"},
	{Key: "inv_lt", Section: SecAssets, Group: "Other non-current assets", Label: "Investments in group concerns and other long-term investments"},
	{Key: "adv_capital", Section: SecAssets, Group: "Other non-current assets", Label: "Advances to suppliers of capital goods"},
	{Key: "def_recv", Section: SecAssets, Group: "Other non-current assets", Label: "Deferred receivables maturing after one year"},
	{Key: "debtors_6m", Section: SecAssets, Group: "Other non-current assets", Label: "Debtors more than six months old"},
	{Key: "nc_other", Section: SecAssets, Group: "Other non-current assets", Label: "Other non-current assets (dues from directors, deposits, non-consumable spares)"},
	{Key: "intangibles", Section: SecAssets, Group: "Intangible assets", Label: "Intangibles (goodwill, patents, preliminary expenses, bad debts not provided for)"},
}

var (
	inputByKey = map[string]Input{}
	inputOrder = map[string]int{}
)

func init() {
	for i, in := range Inputs {
		inputByKey[in.Key] = in
		inputOrder[in.Key] = i
	}
}

// Row styles.
const (
	Head  = "head"
	Line  = "line"
	Total = "total"
)

// row is one row of a form: a label and how to read each year's value.
type row struct {
	label string
	style string
	cell  func(y *Computed) Cell
}

func money(f func(y *Computed) Paise) func(*Computed) Cell {
	return func(y *Computed) Cell { return MoneyCell(f(y)) }
}

func in(key string) func(*Computed) Cell {
	return func(y *Computed) Cell { return MoneyCell(y.v(key)) }
}

func head(label string) row { return row{label: label, style: Head} }

// Form II
var operatingRows = []row{
	{"1. Gross sales", Head, nil},
	{"   i. Domestic sales", Line, in("sales_dom")},
	{"   ii. Export sales", Line, in("sales_exp")},
	{"   Total gross sales", Total, money(func(y *Computed) Paise { return y.GrossSales })},
	{"2. Less: duties and taxes", Line, in("duties")},
	{"3. Net sales (1 - 2)", Total, money(func(y *Computed) Paise { return y.NetSales })},
	{"4. Rise (+) or fall (-) in net sales over the previous year, %", Line, func(y *Computed) Cell { return y.SalesGrowth }},
	{"5. Cost of sales", Head, nil},
	{"   i. Raw materials consumed", Line, in("rm")},
	{"   ii. Other spares consumed", Line, in("spares")},
	{"   iii. Power and fuel", Line, in("power")},
	{"   iv. Direct labour", Line, in("labour")},
	{"   v. Other manufacturing expenses", Line, in("mfg_other")},
	{"   vi. Depreciation", Line, in("dep")},
	{"   vii. Sub-total (i to vi)", Total, money(func(y *Computed) Paise { return y.ManufSub })},
	{"   viii. Add: opening stock in process", Line, money(func(y *Computed) Paise { return y.OpenSIP })},
	{"   ix. Less: closing stock in process", Line, in("stock_sip")},
	{"   x. Cost of production", Total, money(func(y *Computed) Paise { return y.COP })},
	{"   xi. Add: opening stock of finished goods", Line, money(func(y *Computed) Paise { return y.OpenFG })},
	{"   xii. Less: closing stock of finished goods", Line, in("stock_fg")},
	{"   xiii. Total cost of sales", Total, money(func(y *Computed) Paise { return y.COS })},
	{"6. Selling, general and administrative expenses", Line, in("sga")},
	{"7. Sub-total (5 + 6)", Total, money(func(y *Computed) Paise { return y.CostSub })},
	{"8. Operating profit before interest (3 - 7)", Total, money(func(y *Computed) Paise { return y.OPBI })},
	{"9. Interest", Line, money(func(y *Computed) Paise { return y.Interest })},
	{"   of which on term loans", Line, in("int_tl")},
	{"10. Operating profit after interest (8 - 9)", Total, money(func(y *Computed) Paise { return y.OPAI })},
	{"11. Add: other non-operating income", Line, in("oth_inc")},
	{"    Less: other non-operating expenses", Line, in("oth_exp")},
	{"12. Profit before tax", Total, money(func(y *Computed) Paise { return y.PBT })},
	{"13. Provision for taxes", Line, in("tax")},
	{"14. Net profit after tax (12 - 13)", Total, money(func(y *Computed) Paise { return y.PAT })},
	{"15. Dividend paid", Line, in("div")},
	{"16. Retained profit (14 - 15)", Total, money(func(y *Computed) Paise { return y.Retained })},
	{"17. Retained profit as % of net profit", Line, func(y *Computed) Cell {
		if y.PAT <= 0 {
			return NA("no net profit")
		}
		return PctCell(NewRatio(y.Retained, y.PAT), "no net profit")
	}},
}

// Form III
var balanceRows = []row{
	head("Liabilities"),
	head("Current liabilities"),
	{"1. Short-term borrowings from banks", Line, in("bank_wc")},
	{"2. Short-term borrowings from others", Line, in("st_other")},
	{"3. Sundry creditors for purchases", Line, in("creditors")},
	{"4. Advances from customers", Line, in("adv_cust")},
	{"5. Provision for taxation", Line, in("prov_tax")},
	{"6. Dividend payable", Line, in("div_pay")},
	{"7. Other statutory liabilities due within one year", Line, in("statutory")},
	{"8. Instalments of term loans and deposits due within one year", Line, in("tl_current")},
	{"9. Other current liabilities and provisions", Line, in("ocl_other")},
	{"10. Sub-total (2 to 9): other current liabilities", Total, money(func(y *Computed) Paise { return y.OCL })},
	{"11. Total current liabilities (1 + 10)", Total, money(func(y *Computed) Paise { return y.TCL })},
	head("Term liabilities"),
	{"12. Debentures not maturing within one year", Line, in("debentures")},
	{"13. Preference shares redeemable after one year", Line, in("pref")},
	{"14. Term loans, excluding instalments due within one year", Line, in("tl")},
	{"15. Deferred payment credits", Line, in("dpc")},
	{"16. Term deposits repayable after one year", Line, in("deposits")},
	{"17. Unsecured loans from promoters, partners or relatives", Line, in("promoter")},
	{"18. Other term liabilities", Line, in("tl_other")},
	{"19. Total term liabilities", Total, money(func(y *Computed) Paise { return y.TermLiab })},
	{"20. Total outside liabilities (11 + 19)", Total, money(func(y *Computed) Paise { return y.TOL })},
	head("Net worth"),
	{"21. Share or proprietor's capital", Line, in("capital")},
	{"22. General reserve", Line, in("gen_res")},
	{"23. Revaluation reserve", Line, in("reval")},
	{"24. Other reserves", Line, in("oth_res")},
	{"25. Surplus (+) or deficit (-) in P&L account", Line, in("pl_surplus")},
	{"26. Net worth", Total, money(func(y *Computed) Paise { return y.NW })},
	{"27. Total liabilities (20 + 26)", Total, money(func(y *Computed) Paise { return y.TotalLiab })},
	head("Assets"),
	head("Current assets"),
	{"28. Cash and bank balances", Line, in("cash")},
	{"29. Investments other than long-term", Line, in("inv_st")},
	{"30. Domestic receivables up to six months", Line, in("recv_dom")},
	{"31. Export receivables", Line, in("recv_exp")},
	{"32. Instalments of deferred receivables due within one year", Line, in("def_recv_cur")},
	{"33. Inventory: raw materials", Line, in("stock_rm")},
	{"    stock in process", Line, in("stock_sip")},
	{"    finished goods", Line, in("stock_fg")},
	{"    other consumable spares", Line, in("stock_spares")},
	{"34. Advances to suppliers of raw materials and spares", Line, in("adv_supp")},
	{"35. Advance payment of taxes", Line, in("adv_tax")},
	{"36. Other current assets", Line, in("ca_other")},
	{"37. Total current assets", Total, money(func(y *Computed) Paise { return y.TCA })},
	head("Fixed assets"),
	{"38. Gross block", Line, in("gross_block")},
	{"39. Less: accumulated depreciation", Line, in("acc_dep")},
	{"40. Net block", Total, money(func(y *Computed) Paise { return y.NetBlock })},
	head("Other non-current assets"),
	{"41. Investments in group concerns and long-term investments", Line, in("inv_lt")},
	{"42. Advances to suppliers of capital goods", Line, in("adv_capital")},
	{"43. Deferred receivables maturing after one year", Line, in("def_recv")},
	{"44. Debtors more than six months old", Line, in("debtors_6m")},
	{"45. Other non-current assets", Line, in("nc_other")},
	{"46. Total other non-current assets", Total, money(func(y *Computed) Paise { return y.NonCurrent })},
	{"47. Intangible assets", Line, in("intangibles")},
	{"48. Total assets (37 + 40 + 46 + 47)", Total, money(func(y *Computed) Paise { return y.TotalAssets })},
	{"49. Difference: total liabilities less total assets (must be nil)", Total, func(y *Computed) Cell { return DiffCell(y.Diff) }},
	{"50. Tangible net worth (26 - 47)", Total, money(func(y *Computed) Paise { return y.TNW })},
	{"51. Net working capital (37 - 11)", Total, money(func(y *Computed) Paise { return y.NWC })},
}

// Form IV
var currentRows = []row{
	head("A. Current assets (amount, then months held)"),
	{"1. Raw materials", Line, in("stock_rm")},
	{"   months' consumption", Line, func(y *Computed) Cell { return y.Hold["rm"] }},
	{"2. Other consumable spares", Line, in("stock_spares")},
	{"   months' consumption", Line, func(y *Computed) Cell { return y.Hold["spares"] }},
	{"3. Stock in process", Line, in("stock_sip")},
	{"   months' cost of production", Line, func(y *Computed) Cell { return y.Hold["sip"] }},
	{"4. Finished goods", Line, in("stock_fg")},
	{"   months' cost of sales", Line, func(y *Computed) Cell { return y.Hold["fg"] }},
	{"5. Domestic receivables", Line, in("recv_dom")},
	{"   months' domestic sales", Line, func(y *Computed) Cell { return y.Hold["recv_dom"] }},
	{"6. Export receivables", Line, in("recv_exp")},
	{"   months' export sales", Line, func(y *Computed) Cell { return y.Hold["recv_exp"] }},
	{"7. Advances to suppliers", Line, in("adv_supp")},
	{"8. Other current assets (cash, investments, deferred instalments, advance tax, other)", Line, money(func(y *Computed) Paise { return y.CAOtherAll })},
	{"9. Total current assets", Total, money(func(y *Computed) Paise { return y.TCA })},
	head("B. Current liabilities other than bank borrowings"),
	{"10. Creditors for purchases", Line, in("creditors")},
	{"    months' purchases", Line, func(y *Computed) Cell { return y.Hold["creditors"] }},
	{"    purchases worked out (consumption + closing - opening raw materials)", Line, money(func(y *Computed) Paise { return y.Purchases })},
	{"11. Advances from customers", Line, in("adv_cust")},
	{"12. Statutory liabilities (taxation, dividend, other statutory)", Line, money(func(y *Computed) Paise { return y.v("prov_tax") + y.v("div_pay") + y.v("statutory") })},
	{"13. Other current liabilities (short-term from others, instalments, other)", Line, money(func(y *Computed) Paise { return y.v("st_other") + y.v("tl_current") + y.v("ocl_other") })},
	{"14. Total current liabilities other than bank borrowings", Total, money(func(y *Computed) Paise { return y.OCL })},
}

// Form V, second method
var tandonRows = []row{
	{"1. Total current assets", Line, money(func(y *Computed) Paise { return y.TCA })},
	{"2. Other current liabilities (other than bank borrowings)", Line, money(func(y *Computed) Paise { return y.OCL })},
	{"3. Working capital gap (1 - 2)", Total, money(func(y *Computed) Paise { return y.WCG })},
	{"4. Minimum stipulated net working capital (margin on current assets)", Line, money(func(y *Computed) Paise { return y.MinNWC })},
	{"5. Actual or projected net working capital", Line, money(func(y *Computed) Paise { return y.NWC })},
	{"6. Item 3 minus item 4", Line, money(func(y *Computed) Paise { return y.Item6 })},
	{"7. Item 3 minus item 5", Line, money(func(y *Computed) Paise { return y.Item7 })},
	{"8. Maximum permissible bank finance (lower of 6 and 7, not below nil)", Total, money(func(y *Computed) Paise { return y.MPBF })},
	{"9. Excess borrowing: shortfall in net working capital (4 - 5)", Line, money(func(y *Computed) Paise { return y.NWCShortfall })},
	{"10. Bank borrowings in the balance sheet", Line, in("bank_wc")},
	{"11. Bank borrowings above item 8", Line, func(y *Computed) Cell { return FlagIfPositive(y.BankOverMPBF) }},
}

// Turnover method
var turnoverRows = []row{
	{"1. Turnover: gross sales of the year", Line, money(func(y *Computed) Paise { return y.GrossSales })},
	{"2. Working-capital requirement (share of turnover)", Line, money(func(y *Computed) Paise { return y.TReq })},
	{"3. Borrower's minimum margin (share of turnover)", Line, money(func(y *Computed) Paise { return y.TMargin })},
	{"4. Item 2 minus item 3", Line, money(func(y *Computed) Paise { return y.TMinShare })},
	{"5. Actual or projected net working capital", Line, money(func(y *Computed) Paise { return y.NWC })},
	{"6. Shortfall in the borrower's margin (3 - 5, if positive)", Line, func(y *Computed) Cell { return FlagIfPositive(y.TShortfall) }},
	{"7. Item 2 minus item 5 (not below nil)", Line, money(func(y *Computed) Paise { return y.TReqLessNWC })},
	{"8. Bank finance by the turnover method (lower of 4 and 7)", Total, func(y *Computed) Cell { return y.TBankCell }},
}

// Ratios
var ratioRows = []row{
	{"Current ratio (total current assets / total current liabilities)", Line, func(y *Computed) Cell { return y.CurrentRatio }},
	{"Net working capital", Line, money(func(y *Computed) Paise { return y.NWC })},
	{"Tangible net worth used for the ratios below", Line, money(func(y *Computed) Paise { return y.TNWForRatio })},
	{"TOL / TNW (total outside liabilities / tangible net worth)", Line, func(y *Computed) Cell { return y.TOLTNW }},
	{"Term liabilities / TNW", Line, func(y *Computed) Cell { return y.TLTNW }},
	{"DSCR: (PAT + depreciation + term-loan interest) / (term-loan principal + term-loan interest)", Line, func(y *Computed) Cell { return y.DSCR }},
	{"   cash accrual available for debt service", Line, money(func(y *Computed) Paise { return y.DSCRNum })},
	{"   debt service due", Line, money(func(y *Computed) Paise { return y.DSCRDen })},
	{"Net profit after tax as % of net sales", Line, func(y *Computed) Cell { return PctCell(NewRatio(y.PAT, y.NetSales), "no net sales") }},
	{"Operating profit before interest as % of net sales", Line, func(y *Computed) Cell { return PctCell(NewRatio(y.OPBI, y.NetSales), "no net sales") }},
}

// Fund-flow rows; each column is the change from the year before.
type flowRow struct {
	label string
	style string
	get   func(f *Flow) Paise
}

var flowRows = []flowRow{
	{"1. Long-term sources", Head, nil},
	{"   a. Net profit after tax", Line, func(f *Flow) Paise { return f.SrcProfit }},
	{"   b. Depreciation charged", Line, func(f *Flow) Paise { return f.SrcDep }},
	{"   c. Increase in capital and reserves other than retained profit", Line, func(f *Flow) Paise { return f.SrcCapital }},
	{"   d. Increase in term liabilities", Line, func(f *Flow) Paise { return f.SrcTermLiab }},
	{"   e. Decrease in gross block", Line, func(f *Flow) Paise { return f.SrcGross }},
	{"   f. Decrease in non-current and intangible assets", Line, func(f *Flow) Paise { return f.SrcNonCurrent }},
	{"   g. Others: accumulated depreciation up by more than the charge", Line, func(f *Flow) Paise { return f.SrcAccDep }},
	{"   Total", Total, func(f *Flow) Paise { return f.Sources }},
	{"2. Long-term uses", Head, nil},
	{"   a. Net loss", Line, func(f *Flow) Paise { return f.UseLoss }},
	{"   b. Decrease in term liabilities", Line, func(f *Flow) Paise { return f.UseTermLiab }},
	{"   c. Increase in gross block", Line, func(f *Flow) Paise { return f.UseGross }},
	{"   d. Increase in non-current and intangible assets", Line, func(f *Flow) Paise { return f.UseNonCurrent }},
	{"   e. Dividend paid", Line, func(f *Flow) Paise { return f.UseDividend }},
	{"   f. Decrease in capital and reserves other than retained profit (drawings, write-offs)", Line, func(f *Flow) Paise { return f.UseCapital }},
	{"   g. Others: accumulated depreciation down, or up by less than the charge (disposals)", Line, func(f *Flow) Paise { return f.UseAccDep }},
	{"   Total", Total, func(f *Flow) Paise { return f.Uses }},
	{"3. Long-term surplus (+) or deficit (-) (1 - 2)", Total, func(f *Flow) Paise { return f.LTSurplus }},
	{"4. Increase (+) or decrease (-) in current assets", Line, func(f *Flow) Paise { return f.DeltaCA }},
	{"   of which inventories", Line, func(f *Flow) Paise { return f.DeltaInventory }},
	{"   of which receivables", Line, func(f *Flow) Paise { return f.DeltaReceivables }},
	{"   of which other current assets", Line, func(f *Flow) Paise { return f.DeltaCAOther }},
	{"5. Increase (+) or decrease (-) in current liabilities other than bank borrowings", Line, func(f *Flow) Paise { return f.DeltaOCL }},
	{"6. Increase (+) or decrease (-) in working capital gap (4 - 5)", Total, func(f *Flow) Paise { return f.DeltaWCG }},
	{"7. Net surplus (+) or deficit (-) (3 - 6)", Total, func(f *Flow) Paise { return f.NetSurplus }},
	{"8. Increase (+) or decrease (-) in bank borrowings", Line, func(f *Flow) Paise { return f.DeltaBank }},
	{"9. Unreconciled: 7 + 8 (nil when both balance sheets balance)", Total, func(f *Flow) Paise { return f.Unreconciled }},
}

// Form titles and the note under each, in export order.
var formTitles = []struct{ ID, Title, Note string }{
	{"operating", "Form II: Operating statement", "Closing stocks are read from the balance sheet, so one figure is typed once. Opening stocks are the previous year's closing stocks; only the earliest year takes typed opening stocks."},
	{"balance", "Form III: Analysis of balance sheet", "Line 49 must be nil in every year. A year that does not balance makes every ratio and assessment below unreliable, and the exports are stamped DRAFT."},
	{"current", "Form IV: Comparative statement of current assets and current liabilities", "Months held = amount x months in the period / the year's figure. A holding period with no base figure (no export sales, say) is shown as not defined, never as nought."},
	{"tandon", "Form V (a): Assessment by the second method of lending (Tandon Working Group)", "The Reserve Bank withdrew the MPBF prescription and left the method to each bank. This is the second method as it is commonly described: the borrower funds a margin on current assets from long-term sources. Your bank decides whether it applies and at what margin."},
	{"turnover", "Form V (b): Assessment by the turnover method (Nayak Committee)", "RBI: working capital for small units with limits up to Rs 5 crore computed on a minimum 20% of estimated turnover; requirement 25% of projected turnover, borrower's margin 5%. Where the borrower's net working capital is more than that margin, the larger figure is reckoned and the bank finances only the rest (RBI Master Circular, 11 Aug 2005, Annexure I (iv)), hence the lower of items 4 and 7. Turnover here is gross sales as entered; your bank may define it with or without GST."},
	{"flow", "Form VI: Fund flow statement", "Each column is the change from the year before it. Line 9 is nil whenever both balance sheets balance; anything else is the imbalance carried through."},
	{"ratios", "Key ratios", "Benchmarks are the ones you set from your bank's sanction terms. With none set, the tool shows the ratio and passes no verdict."},
}
