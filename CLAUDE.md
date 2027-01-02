# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Personal finance tracker: Go backend (hexagonal / ports-and-adapters) + SvelteKit frontend, deployed as **two processes behind Caddy** in one container (`Dockerfile`, `Caddyfile`): Go on `:8080` serves `/api/*` and `/auth/*`, the SvelteKit node server on `:3000` serves everything else. The frontend is *not* embedded in the Go binary (the `assets.go` mentioned in `readme.md` does not exist).

## Commands

Go is not on `PATH` in this WSL shell — only the Windows toolchain is available:

```bash
GO="/mnt/c/Program Files/Go/bin/go.exe"
```

Backend (run from `backend/`):

```bash
"$GO" test ./...                                          # all tests
"$GO" test ./internal/core/services/ -run TestFIFO_PartialSellAcrossTwoLots -v   # single test
"$GO" vet ./...
"$GO" run ./cmd/server/main.go                            # serves :8080
```

Frontend (run from `frontend/`):

```bash
npm run dev      # :5173, proxies /api + /auth to localhost:8080 (vite.config.ts)
npm run lint     # prettier --check + eslint
npm run format   # prettier --write
npm run check    # svelte-check / typecheck
npm run build    # adapter-node output in build/
```

Local dev = backend on 8080 + `npm run dev`; hit the vite port so the proxy handles the API.

## Runtime modes (`APP_ENV`)

| value | repositories | auth |
| --- | --- | --- |
| unset (default) | in-memory, **seeded** with user `demo` / password `demo` | real `AuthMiddleware` |
| `demo` | in-memory, empty | `DemoMiddleware` — hardcodes `userID = 1`, no login |
| `production` | Postgres (`DATABASE_URL` required, else `log.Fatal`) | real `AuthMiddleware` |

`backend/.env` exists but is **not loaded** (no dotenv dependency, and its keys `USE_MEMORY_DB`/`PORT` are not read by the code) — export `APP_ENV`/`DATABASE_URL` yourself. The listen port is hardcoded to `8080`.

Postgres schema lives in `backend/scripts/schema.sql`; there is no migration tooling and no signup endpoint (users are inserted manually, hash via `backend/scripts/create_password_hash.go`).

## Architecture

`backend/internal/core/ports/ports.go` is the single contract file: driving ports (`*Service`) and driven ports (`*Repository`) plus the `Repositories` aggregate. Services depend only on ports; `cmd/server/main.go` is the composition root that picks an implementation, wires services, and declares every route.

Adding a resource touches, in order:

1. `internal/core/domain/<x>.go` — struct with camelCase JSON tags; domain errors go in `domain/errors.go`
2. `internal/core/ports/ports.go` — driving + driven interface, and a getter on `Repositories`
3. `internal/core/services/<x>_service.go` — constructor returns the **port interface**, struct is unexported
4. **both** `adapters/repository/memory/` and `adapters/repository/postgres/` implementations, plus the getter in `memory/memory.go` and `postgres/postgres.go`
5. `adapters/handler/httpadapter/<x>_handler.go`
6. routes in `main.go`

### Ownership is enforced in the service layer, nowhere else

Repositories are user-agnostic — `GetBudgetByID(id)` returns any user's row. Middleware puts the authenticated id in the request context under the **string key** `"userID"`; handlers read `r.Context().Value("userID").(int)` and pass it as the first argument to every service method. Services then compare `entity.UserID != userID` (or route through a parent service, e.g. `tradeService` validates via `depotService.GetDepotByID`) and return `domain.ErrUnauthorized` / `Err*NotFound`. A new service method without that check is a cross-tenant data leak.

Trades carry no `UserID`; ownership is reached through `DepotID` (see the stocks section).

### Balances are recomputed by the repository, not the service

`SaveTransaction` / `UpdateTransaction` / `DeleteTransaction` also adjust `wallets.balance_cents` and `budgets.balance_cents` (in Postgres inside one SQL transaction; the memory adapter mirrors this by hand). Any change to that arithmetic must be applied to **both** adapters or the demo/test behaviour silently diverges from production.

### Stocks: trades are stored, lots are derived

A depot is bound to a wallet. **Only trades are persisted** — there is no `lots` table. Lots, positions and realized gains are recomputed on every read by replaying the depot's trade history through the pure engine in `internal/core/services/fifo.go` (`buildPortfolio`), so backdated trades, edits and deletes are correct by construction.

- A trade stores the **total consideration** (`TotalInCents`, what the bank charged); the price per share is derived. `FeesInCents`/`TaxesInCents` are stored but deliberately excluded from every calculation for now — `Trade.CashFlowInCents()` is the single place to add them.
- `validateTradeHistory` is the one gate for all three mutations: create validates `existing ∪ {new}`, update validates the list with the trade swapped in, delete validates the list without it. An uncovered sell is `ErrInsufficientShares` and nothing is written.
- Sorting is `(Timestamp, BUY-before-SELL, ID)` with an unsaved trade (`ID == 0`) last. The UI only sends dates, so equal timestamps are the normal case, and buys must be processed first for a same-day buy-then-sell to work. Trade timestamps are pinned to **12:00 UTC** at the write boundary because `transactions.date` is a `DATE` column.
- The engine is **tolerant on read** (an uncovered sell is recorded as unmatched, never booked as gain) and **strict on write**.
- `tradeService` writes the trade first and the wallet transaction second, compensating by deleting the trade if the second write fails: a trade without cash movement is visible and repairable, an orphan transaction would not be. `UpdateTrade` **patches** the linked transaction (the user may have added a budget/tags to it from the transactions view) and refuses moving a trade to another depot.
- `depotService.DeleteDepot` refuses while the depot still has trades (`ErrNotEmpty`), because their cash transactions would stay behind on the wallet.

Query side is `PortfolioService`: `GET /api/depots/{id}/portfolio` (positions with their open lots plus totals) and `GET /api/depots/{id}/trades` (history, each sell annotated with cost basis, proceeds and realized gain). `TradeDTO.CanDelete` is computed by re-running the validator without that trade, so the UI can grey out a delete the service would refuse — same idea as `CanDelete` on wallets and budgets. `GET /api/depots` returns `DepotDTO` with the invested sum per depot.

### Stock splits

A `StockSplit` (`domain/stock_split.go`) turns `SharesBefore` shares into `SharesAfter` (any ratio, also reverse), per depot and stock, with `Date` (DATE, 12:00 UTC, not in the future because the replay does not know today). It lives in `stock_splits` but goes through `TradeRepository`/`TradeService` (`POST /api/depots/{id}/splits`, `DELETE /api/splits/{id}`). Trades are never rewritten: `buildPortfolio` takes the splits beside the trades and converts the open lots before the trades of that day; their cost stays. Everything that replays trades needs both, including `validateTradeHistory` (so a split that sells depend on cannot be deleted) and `paidTaxByStock`. The holding as a whole is rounded to six decimals, the most a trade can be entered with, so it can still be sold completely. The stored stock price is shared by all users and the service leaves it alone; a refresh refuses jumps of more than 10 % without confirmation, so after a split `StockSplitDialog.svelte` fetches the price and confirms a jump that fits the ratio, or offers to convert a price set by hand (no ticker). Existing databases get the table from `backend/scripts/migrate_stock_splits.sql`.

### Prepaid tax (Vorabpauschale)

A `PrepaidTax` (`domain/prepaid_tax.go`) is tax paid on a position before selling it, per depot and stock, with `Date` (DATE, 12:00 UTC) and the expense it booked on the depot's wallet and budget (`WalletTransactionID`). It lives in the `prepaid_taxes` table but goes through `TradeRepository`/`TradeService` (`POST /api/depots/{id}/prepaid-taxes`, `DELETE /api/prepaid-taxes/{id}`), which refuse a payment on a day the depot holds no shares of the stock (`ErrNoPosition`). Like lots, the credited amount is derived on read: `paidTaxByStock` (`services/prepaid_tax.go`) replays trades and payments (same day: buys, payments, sells), and each sell uses up the share of the paid tax that belonged to the shares sold, so selling everything clears it. Each position carries `PaidTaxInCents`, `EstimatedTaxInCents` (`Depot.EstimatedTaxInCents`: the depot's `TaxRateBasisPoints` on the unrealized gain, or on the whole value with `TaxOnFullValue`, minus the paid tax, never negative) and its `PrepaidTaxes`. Deleting a depot cascades its payments; their expenses stay on the wallet. Existing databases get the table from `backend/scripts/migrate_prepaid_taxes.sql`.

The rate defaults to 18.5 % in the dialog, the schema and the import (`DefaultTaxRateBasisPoints`: an equity ETF with 30 % Teilfreistellung); the API takes a missing rate as 0. An Altersvorsorgedepot is an ordinary depot with the user's personal rate on the whole value, because its payouts are taxed in full and cashing out early means repaying the grants; it never gets a prepaid tax. Its grant is booked as an income on the depot's wallet. The estimate is only shown on the depot page: wealth, FIRE and the retirement estimates stay before tax. Existing databases are migrated by `backend/scripts/migrate_depot_tax.sql`.

### Bills

A bill (`domain/bill.go`) is a recurring expense with a stored `NextDueDate` (DATE, pinned to 12:00 UTC) and a separate `DueDay` (1-31) so a bill due on the 31st returns there after a shorter month. `POST /api/bills/{id}/pay` books an expense dated today through `TransactionService` and then advances the due date one month (deleting the transaction again if the advance fails); `/skip` only advances. Only `MONTHLY` exists so far. Bills replaced the former transaction templates and template groups.

### Debts

A debt (`domain/debt.go`) is money lent (`OWED_TO_ME`) or borrowed (`OWED_BY_ME`) through a wallet, with an optional `DueDate` (DATE, 12:00 UTC). It is **not a transaction** and never shows up in the transactions list, but it is part of the wallet balance: `DebtRepository` applies `Debt.WalletEffectInCents()` to `wallets.balance_cents` on save, swaps it on update and undoes it on delete (both adapters, and both `RecalculateWalletBalances` include debts). Deleting a debt therefore means "settled": the money goes back to (or out of) the wallet. A wallet with open debts cannot be deleted (`ErrUsedByDebt`). Wealth on the dashboard counts the net of the open debts (`lib/debts.ts`). Existing databases are migrated from the old `transactions.is_debt` flag by `backend/scripts/migrate_debts.sql`; imports turn `isDebt` rows into debts.

### Loans

A debt of the user's with an interest rate, a fixed monthly payment or `OutsideWallet` is a loan (`Debt.IsLoan`, `domain/loan.go`); only `OWED_BY_ME` and never the shared debt. `OutsideWallet` means the borrowed money never came into the wallet (the bank paid the seller of a house), so the debt itself has no wallet effect (also in both `RecalculateWalletBalances`); its payments always do. `POST /api/debts/{id}/pay` books the monthly payment as up to two expenses, all or nothing: the interest (a twelfth of the yearly rate on the balance) on `Debt.BudgetID` and the repayment on `Debt.RepaymentBudgetID`. Both are linked to the debt (`Transaction.IsLoanPart`): `FullPriceInCents` equals `AmountInCents`, and `DebtShareInCents` does too for the repayment but is 0 for the interest, so only deleting or editing the repayment corrects the debt. The frontend sends their common description ("House rate", in the language of that moment), which makes a grouped search show them as one line. Then `NextPaymentDate` advances a month, back to `PaymentDay`, with the same rollback as bills. `POST /api/debts/{id}/repay` (`{amountInCents, budgetId, description}`) books an extra repayment as a single such transaction, at most the balance. A loan with payments can neither be deleted nor turned into a simple debt; paid off, it stays in the list.

`GET /api/debts` returns `DebtDTO` with `Outcome` (when and how a loan is expected to end) and `NextPayment` (nil when paid off or after the due date), which the bills page and the dashboard list among the bills (`loanBills` in `lib/debts.ts`); there is no bill row behind it. `GET /api/debts/{id}/projection` continues the loan from today until it is paid off or until `DueDate`, with what is left then; without monthly payments it adds simple interest until the due date. This is only an estimate: such interest is never booked. `LoanChart.svelte` draws it on the loan's own page (`/debts/[id]`, loans only; simple debts have none). Existing databases are migrated by `backend/scripts/migrate_loans.sql`.

### Shared expenses

At most one debt per user is the running balance of shared expenses (`Debt.IsShared`). A shared expense is a normal expense whose `AmountInCents` is only the user's own part, plus `DebtID` and a signed `DebtShareInCents`: the other person's part when the user paid everything, `-AmountInCents` when the other person did. `FullPriceInCents` is what both parts cost together (0 when not shared); it is stored because it cannot be derived when the other person paid. `Transaction.WalletEffectInCents()` is what moves the wallet (the full price, or nothing); budgets and goals only get `AmountInCents`. Both transaction adapters and both `RecalculateWalletBalances` must use it. A debt's row stores only its own part (`Debt.OwnPart`); repositories add the linked shares on read (`Debt.WithLinked`), so outside the repositories `AmountInCents`/`Direction` are always the whole balance, which may be 0 for the shared debt. `POST /api/debts/{id}/settle` (`{amountInCents, paidByMe}`) books money that changed hands on the debt's wallet and keeps the debt. The dialog presets the direction that settles and the whole balance; more than that leaves the rest owed the other way, and the other direction raises the balance; a debt with linked expenses cannot be deleted (`ErrDebtHasExpenses`). Any split is allowed as long as one owes the other something: `AmountInCents` is 0 (and the dialog books no budget) when the user paid something entirely for the other person, and equals the full price when the other person did so for the user. The split is chosen in the frontend (`SplitChoice` in `lib/debts.ts`): half by default, where the odd cent goes to whoever did not pay unless switched, everything for whoever did not pay, or a typed part. An expense the other person paid is filed under the debt's wallet only because every transaction needs one: a search filtered by wallet leaves it out and sums `WalletEffectInCents` (both adapters). Existing databases are migrated by `backend/scripts/migrate_shared_expenses.sql`.

### Pensions

A pension (`domain/pension.go`) is a retirement account known only by its last reported balance (`BalanceInCents` as of `BalanceDate`, DATE pinned to 12:00 UTC), plus an optional monthly contribution and an expected annual growth in basis points. It moves no money and is tied to no wallet; the balances only count towards wealth when switched on in the dashboard's menu. `GET /api/pensions` returns a `PensionOverview`: each pension with its estimate at 1 January of the user's `RetirementYear` (nil without one) and the totals. The projection is deliberately simple (`Pension.ProjectedValueInCents`): per whole year, add twelve contributions, then grow once; a trailing partial year only adds contributions. Monthly income is `PensionWithdrawalRateBasisPoints` (the global 4 % rule) of the projected value / 12. Existing databases get the table from `backend/scripts/migrate_pensions.sql`.

A pension of type `STATE` (gesetzliche Rente) has no balance and adds nothing to wealth: it stores the two monthly amounts of its statement (`BalanceDate`), earned so far (`GuaranteedMonthlyInCents`) and projected with contributions until retirement (`ProjectedMonthlyInCents`). Both are used as they are, never raised; the user updates them when they change.

### Coast FIRE and FIRE

`GetPensionOverview` also answers when the user could stop paying in (`domain/coast.go`, a tile on the pensions page). It needs `User.TargetMonthlyIncomeInCents` (all income together, as an amount at retirement, set with the retirement year in `RetirementPlanPanel.svelte` on the pensions page, which saves each change at once; `PATCH /api/users/me` always sets every value of the plan). `EstimateCoast` compares the target with the income at retirement when contributions stop on a given day: savings and retirement depots keep growing without contributions, the state pension is interpolated between its two amounts. No amount is adjusted for inflation: the 2 % in `lib/retirement.ts` (`todaysValueInCents`) only tell in that panel what the target is worth today. `EstimateFire` answers the same for living off the retirement depots right away: their value of that day at the 4 % rule against the target, without pensions (they do not pay out before retirement). Each estimate carries the income behind its percentage (`MonthlyIncomeInCents`), lean and FIRE also the one when stopping on the day the goal is reached (`WhenReached`); the tiles show percentages, or all of them amounts after a click on any tile (barista includes the job, lean is what the depots pay until retirement, so neither is what its percentage is based on); the tooltips explain the amounts. Two variants build on them. `EstimateLean`: stop working for good and have the target only from retirement on; the depots keep paying what they pay on that day, without growth (it is taken out), plus the pensions as if contributions stopped then. Its income is also the one after retirement in the FIRE tile's tooltip. `EstimateBarista`: FIRE with the target reduced by `User.BaristaMonthlyIncomeInCents`, which that panel only asks for while the tile is picked (`backend/scripts/migrate_barista_fire.sql`). Which of the tiles the page shows is picked there too and kept per browser in the cookie `retirement_goals` (coast and retirement by default; hiding retirement is stored as `no-retirement`). The tiles are milestones in the order of `RETIREMENT_GOALS`, each letting the user give up more (saving, the career, working on less, working), and end with the monthly income at retirement as planned. Without any goal tile, the current monthly income stands in (`CurrentMonthlyIncomeInCents`: today's values at the 4 % rule plus the state pension earned so far, without growth, so it is not what the percentages are based on). Existing databases are migrated by `backend/scripts/migrate_coast_fire.sql`.

### Assets

An asset (`domain/asset.go`, UI "Sachwerte") is something owned outside wallets, depots and pensions: a `Description`, a `Type` (`REAL_ESTATE`, `VEHICLE`, `OTHER`, shown as an icon), a `ValueInCents` as of `ValuationDate` (DATE, 12:00 UTC) and a user-defined `SortOrder` (`PUT /api/assets/order`, drag and drop like wallets/depots). It is never projected, moves no money and is tied to no wallet; it only adds to total wealth on the dashboard, without a row of its own. Existing databases get the table from `backend/scripts/migrate_assets.sql`.

### Wealth on the dashboard

The wealth tile sums wallets, depots, net debts, pensions and assets, minus the parts left out in its three-dot menu (`WealthMenu.svelte`, `lib/wealth.ts`). The choice is per browser, in the cookie `wealth_excluded` that only the SvelteKit server reads; without it, pensions are left out. The accounts panel lists pensions either way.

### Low balance banners

Above the dashboard's tiles, `ShortfallBanner.svelte` names the wallets that could go below zero from today until in 5 days (`forecastBalances` in `lib/forecast.ts`, computed in the frontend only): a red one when bills and loan payments overdraw a wallet although every income arrives, a blue one for the other wallets that would be overdrawn if no income arrived. Overdue items count as due today, and what is due on the same day is netted.

### Scenarios

The scenarios page plays through "what if" on top of the real data. Nothing is stored: the changes live in the page only, and `POST /api/scenarios/compare` (`{changes, everydaySpendingInCents, retirementYear, targetMonthlyIncomeInCents, baristaMonthlyIncomeInCents}`) only reads. It returns the course as things are (`current`) beside the one with the changes (`changed`), month by month until each one's retirement (30 years without one). The engine is `CompareScenario` in `domain/scenario.go`; `scenarioService` only loads the base and estimates the everyday spending. An unchanged scenario must agree with the pensions and loan pages: `savingsValue` mirrors `projectUntilStopInCents`, `payOff` mirrors `Debt.Projection` (but goes on after a due date), the goals (coast, barista, lean, FIRE; always all, whatever tiles the pensions page shows) use `estimateGoal`. Change those together; a test compares them.

All wallets are one pot, moved by incomes, bills, loan payments, everyday spending and the depots' savings plans. Pension contributions are taken to be paid elsewhere (or to be a bill), so only a changed one costs the wallets. What is overdue or due today counts as due tomorrow. Everyday spending is the average of the expenses of up to 12 past whole months, without transfers, trades and prepaid taxes, minus the planned bills and loan payments; overriding it applies to both courses. A change names a depot, pension or loan by id, and only the user's own are loaded, so a foreign id is `ErrInvalidScenarioTarget`.

### Savings goals

A goal (`domain/goal.go`, UI "Sparziele") is an envelope like a budget: money is either in a budget or in a goal, and it stays on its wallet, so wealth is unchanged. `goals.balance_cents` is never written by save/update: it moves through transactions booked on the goal (`Transaction.GoalID`, at most one of `BudgetID`/`GoalID`, adjusted in **both** transaction adapters like budget balances) and through `POST /api/goals/transfer` (`{from, to: {kind: BUDGET|GOAL, id}, amount}`, any combination). An `IncomeShare` has `BudgetID` or `GoalID` (the other 0). A goal can only be deleted when its balance is 0 and no income pays into it; its transactions then lose the goal (`ON DELETE SET NULL`). The frontend keys mixed budget/goal selects as `"b:<id>"` / `"g:<id>"` (`lib/goals.ts`). Existing databases are migrated by `backend/scripts/migrate_goals.sql`.

### Tags

A tag (`domain/tag.go`) is a name plus a `#rrggbb` color, unique per user ignoring case. Transactions refer to tags by id: `Transaction.TagIDs` (and `TransactionDTO.TagIDs`) live in the `transactions.tags` JSONB column as a list like `[3, 7]`; there is no join table. `UpdateTransaction` keeps the tags when `tagIds` is left out (nil) and clears them for `[]`. `TagRepository.DeleteTag` also strips the id from every transaction (both adapters). `GET /api/transactions/search?tag_id=` filters by tag. Existing databases are migrated from the old free-text tags by `backend/scripts/migrate_tags.sql`.

### Bulk changes

`POST /api/transactions/bulk` (`domain.TransactionBulkChange`) sets a budget or goal, sets a wallet, and adds or removes tags on many transactions, all or nothing; what is left out stays. The wallet is left alone on shared expenses the other person paid (no wallet of the user's was involved). Unlike a single update, it un-hides a hidden budget only when a transaction is newly booked on it. On the transactions page, `BulkEditBar.svelte` stages the changes and sends them only after they were confirmed.

### Grouped transaction search

Earning an income books one transaction per share, paying a loan one for the interest and one for the repayment. `GET /api/transactions/search?grouped=true` (transactions page, dashboard) pages by *line* instead of by transaction: incomes, or the parts of a loan's payment, with the same date, description and wallet are one line, never split across pages, and share a `TransactionDTO.GroupID` that is derived on read (nil for single lines). `PaginatedTransactions.Lines` drives the page count, `Total` still counts transactions. The grouping rule lives in **both** transaction adapters (`lineKey`); the frontend only collapses equal `groupId`s (`lib/transactionLines.ts`). Budget insights rely on the ungrouped search.

### Conventions

- All money is integer cents (`*InCents`, `*Cents`); share quantities are `float64` and are compared through `quantityEpsilon`/`clampQuantity` in `fifo.go`, never with `== 0` or `> 0`.
- Handler error mapping is per-handler `switch err` over domain errors → 400/401, default 500; mutations return 201 (with body) or 204.
- `importService` reads `data/testdata.json` via a **relative** path, so `ImportTestData` only works when the process cwd is `backend/` (as in the Docker image).
- `DeleteAllUserData` deletes in FK-safe order; every new repository needs `DeleteAllByUser`.

## Tests

Table-free `t.Run` subtests in `backend/internal/core/services/*_test.go` (plus one handler test). The in-memory repositories are the mock — `memory.NewSeededRepositories()` then the real service constructor; no external test doubles, no DB needed.

## Frontend notes

- Svelte 5 runes (`$props`, `$state`) with SvelteKit SSR. Styling is Pico CSS from a CDN in `src/app.html`; no Tailwind, component-scoped `<style>` only.
- Server loads must forward cookies manually — every `+page.server.ts` repeats the same `authedApiFetch` helper that concatenates `cookies.getAll()` into a `Cookie` header and `throw redirect(302, '/login')` on 401. Copy that pattern for new routes.
- Login/logout are client-side `fetch` calls to `/auth/*` (the session cookie is `HttpOnly`, `Secure`, `SameSite=Strict`); `/login` is prerendered.
- `src/lib/types.ts` hand-mirrors the Go domain JSON — update it alongside domain changes.

## Repo gotchas

- The working tree is CRLF while the repo stores LF, and there is no `.gitattributes` — so `git status` shows nearly every file as modified. Use `git diff --ignore-cr-at-eol` (or `-w`) to see real changes, and avoid rewriting whole files unnecessarily.
- CI (`.github/workflows/deploy.yml`) only runs `go test ./...` in `backend/` and then pings a Render deploy hook; the frontend is not built or linted in CI. It pins `go-version: 1.23` while `go.mod` declares `go 1.25.5`, relying on toolchain auto-download.
