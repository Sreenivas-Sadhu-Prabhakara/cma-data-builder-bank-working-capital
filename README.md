# CMA Data Builder (bank working-capital / term-loan)

Part of **Open MSME**, a set of free, open-source tools for micro and small businesses in India and the Philippines
(<https://sreenivas-sadhu-prabhakara.github.io/openmsme/>).

## What it does

You type in each year's profit-and-loss and balance-sheet figures once: two or three audited years, the current
estimate, and projected years, up to eight columns. The tool then lays out the CMA (Credit Monitoring Arrangement)
data an Indian bank asks for with a cash-credit, overdraft or term-loan application:

- **Form II, operating statement.** Closing stocks come from the balance sheet, and opening stocks from the year before.
- **Form III, analysis of balance sheet.** Each year shows the difference between the two sides, which must be nil.
- **Form IV, comparative current assets and liabilities.** Each figure shows the months it is held.
- **Form V (a), second method of lending (Tandon Working Group):** working capital gap, minimum margin, MPBF, and any shortfall in net working capital.
- **Form V (b), turnover method (Nayak Committee):** requirement, borrower's margin, bank finance (the lower of requirement less margin and requirement less actual net working capital).
- **Form VI, fund flow.** Each year is set against the one before, with a reconciliation line.
- **Ratios:** current ratio, TOL/TNW, term liabilities/TNW, DSCR for each year and averaged, and profit margins.

It exports a workbook (`cma-data.xlsx`, one sheet per form plus a notes sheet) and a PDF (`cma-data.pdf`, A4
landscape). Both are stamped **DRAFT**, with the reasons, while any balance sheet fails to balance or the
assessment parameters are unconfirmed.

## Who it is for

MSMEs applying for or renewing a bank CC/OD or term loan, and the accountants and consultants who prepare their files.

## The named rules it implements

| Rule | What the tool does with it | Source (opened) | Checked |
|---|---|---|---|
| Turnover method: working capital for small units with limits up to Rs 5 crore computed on a minimum 20% of estimated turnover (Nayak Committee) | Form V (b): bank finance = the lower of (requirement − borrower's margin) and (requirement − actual or projected NWC), flagged when above the Rs 5 crore ceiling | RBI FAQ on MSME lending, Q.7, "updated as on July 29, 2025" — <https://www.rbi.org.in/scripts/FS_FAQs.aspx?Id=84> | 29 Dec 2026 |
| Turnover method split: requirement 25% of projected turnover, borrower brings 5%, bank at least 20% | Defaults of the two turnover parameters (user-editable) | RBI Master Circular on Management of Advances, UCBs, RBI/2005-06/112, 11 Aug 2005, paras 2.1, 2.2, 2.5 — <https://www.rbi.org.in/Scripts/NotificationUser.aspx?Id=2430&Mode=0>. This is a circular to urban co-operative banks and may be superseded. | 29 Dec 2026 |
| Where the borrower's available NWC is more than 5% of turnover, "the former should be reckoned for assessing the extent of the bank finance" | Form V (b) line 8 takes the lower of line 4 (requirement − margin) and line 7 (requirement − NWC), so surplus NWC reduces the bank finance | Same Master Circular, Annexure I, clarification (iv) | 29 Dec 2026 |
| The MPBF prescription (minimum current ratio 1.33) is withdrawn; banks may use the turnover method, a cash budget, or keep MPBF "with necessary modifications" | Both methods shown as separate calculations; the UI and every export say the bank decides | Same Master Circular, paras 3.1.2 and 3.1.3 | 29 Dec 2026 |
| Second method of lending (Tandon Working Group): borrower's margin 25% of current assets, MPBF = lower of (WCG − margin) and (WCG − actual NWC) | Form V (a); margin and the export-receivables exclusion are parameters | **Not verified in an opened RBI text.** The formula is taken from secondary descriptions; the default 25% is labelled "check with your bank" in the UI and exports | not verified |
| CMA six-form arrangement (Forms II–VI) | Layout of the forms | **Not verified.** The layout is this tool's own working layout, kept in one file (`internal/cma/layout.go`). Banks' templates differ. | not verified |
| Benchmarks (minimum current ratio, minimum DSCR, maximum TOL/TNW) and treating promoter loans as quasi-equity | Blank by default, so no verdict is given; when set, each verdict says "set by you" | The bank's sanction terms. No regulatory figure. | n/a |

The `law_check` that came with this entry says one more thing. RBI's MSME directions (updated 9 February 2026)
bar banks from asking for collateral on micro and small enterprise loans up to Rs 20 lakh. Only one agent checked
that. This tool does not use it.

## Install and run

Go 1.25 or later, standard library only.

```sh
go build
./cma-data-builder-bank-working-capital                 # http://127.0.0.1:8080
./cma-data-builder-bank-working-capital -addr 127.0.0.1:9000 -data ~/cma/acme.json
go test ./...
```

Open the printed address. Enter the earliest year first. Then go to **Checks and export**: fix anything marked
BLOCKING, set and confirm the parameters, and download.

## Your data

Everything is in one JSON file, the `-data` path, which is also shown in the app. Amounts are stored as integer
paise. The file is written with permissions `0600`, so only your own user account (and an administrator of the
machine) can read it. The tool makes no outbound network connection, keeps no logs of figures, and never puts the
business name in a download's file name. If the file is empty, cut off, or not in this tool's layout, the tool
refuses to open it rather than starting a blank one.

## Scope and accuracy: what it does NOT do

- **Not a bank's prescribed form.** The layout is the tool's own working layout. Check it against your bank's current CMA template.
- **No verdict on the method or the limit.** The bank decides which assessment applies, the margins and whether to sanction. "No blocking problem" means only that every balance sheet balances and you confirmed the parameters.
- **No projections made for you**, and no check against your books, audit report or GST returns.
- **Not covered:** Form I (existing and proposed limits), drawing power, non-fund-based limits, the cash-budget method, and the imported/indigenous split of raw materials and spares.
- **Turnover** is gross sales as entered, which is usually without GST. Your bank may define it differently.
- **Rounding:** amounts are exact to the paisa. A percentage of an amount is rounded half away from zero to the paisa. Ratios and months held are rounded half away from zero to two decimals.
- **Units:** you type rupees, not lakh. The workbook holds rupees; the bank's own sheets are often in lakh.
- **DSCR** = (PAT + depreciation + term-loan interest) / (term-loan principal repayable in the year + term-loan interest). The average is total accrual over total debt service across the estimated and projected years. Some banks use other definitions.

## Licence

MIT. See `LICENSE`.
