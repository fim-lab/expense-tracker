package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/fim-lab/expense-tracker/adapters/handler/httpadapter"
	"github.com/fim-lab/expense-tracker/adapters/handler/middleware"
	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/adapters/repository/postgres"
	"github.com/fim-lab/expense-tracker/adapters/stockprice"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
	"github.com/fim-lab/expense-tracker/internal/core/services"
	"github.com/go-chi/chi/v5"
)

const (
	EnvTest       = "test"
	EnvDemo       = "demo"
	EnvProduction = "production"
	DefaultPort   = "8080"
)

func main() {
	env := os.Getenv("APP_ENV")
	var repos ports.Repositories

	switch env {
	case EnvProduction:
		var db *sql.DB
		db, repos = postgres.NewPostgresRepositoryCollection()
		defer db.Close()
	case EnvDemo:
		repos = memory.NewCleanRepositories()
	default:
		repos = memory.NewSeededRepositories()
	}

	// Setup services
	userService := services.NewUserService(repos.UserRepository())
	sessionService := services.NewSessionService(repos.SessionRepository())
	budgetService := services.NewBudgetService(repos.BudgetRepository(), repos.TransactionRepository(), repos.IncomeRepository())
	budgetGroupService := services.NewBudgetGroupService(repos.BudgetGroupRepository())
	walletService := services.NewWalletService(repos.WalletRepository(), repos.TransactionRepository(), repos.IncomeRepository(), repos.DebtRepository())
	priceFetcher := stockprice.NewHTTPPriceFetcher(os.Getenv("STOCK_PRICE_URL_TEMPLATE"))
	stockService := services.NewStockService(repos.StockRepository(), repos.TradeRepository(), priceFetcher)
	depotService := services.NewDepotService(repos.DepotRepository(), repos.WalletRepository(), repos.BudgetRepository(), repos.TradeRepository(), stockService)
	transactionService := services.NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())
	tradeService := services.NewTradeService(repos.TradeRepository(), depotService, transactionService, stockService)
	portfolioService := services.NewPortfolioService(repos.TradeRepository(), depotService, stockService, repos.UserRepository())
	billService := services.NewBillService(repos.BillRepository(), repos.WalletRepository(), repos.BudgetRepository(), transactionService)
	incomeService := services.NewIncomeService(repos.IncomeRepository(), repos.WalletRepository(), repos.BudgetRepository(), repos.GoalRepository(), transactionService)
	debtService := services.NewDebtService(repos.DebtRepository(), repos.WalletRepository(), repos.BudgetRepository(), transactionService)
	pensionService := services.NewPensionService(repos.PensionRepository(), repos.UserRepository(), depotService)
	assetService := services.NewAssetService(repos.AssetRepository())
	scenarioService := services.NewScenarioService(repos.UserRepository(), repos.WalletRepository(), repos.IncomeRepository(), repos.BillRepository(), repos.DebtRepository(), repos.PensionRepository(), repos.AssetRepository(), repos.TransactionRepository(), repos.TradeRepository(), depotService)
	goalService := services.NewGoalService(repos.GoalRepository(), repos.BudgetRepository(), repos.IncomeRepository(), repos.TagRepository())
	tagService := services.NewTagService(repos.TagRepository(), repos.TransactionRepository())
	importService := services.NewImportService(
		repos.UserRepository(),
		repos.BudgetRepository(),
		repos.BudgetGroupRepository(),
		repos.WalletRepository(),
		repos.DepotRepository(),
		repos.TransactionRepository(),
		repos.TradeRepository(),
		repos.BillRepository(),
		repos.IncomeRepository(),
		repos.DebtRepository(),
		repos.PensionRepository(),
		repos.AssetRepository(),
		repos.GoalRepository(),
		repos.TagRepository(),
		stockService,
	)

	// Setup router
	router := chi.NewRouter()
	router.Use(middleware.RequestLogger)

	// Mount routers
	router.Mount("/auth", authRouter(&userService, &sessionService))
	router.Mount("/api", apiRouter(env, &sessionService, &budgetService, &budgetGroupService, &walletService, &depotService, &transactionService, &portfolioService, &tradeService, &userService, &billService, &incomeService, &debtService, &pensionService, &assetService, &goalService, &tagService, &importService, &stockService, &scenarioService))

	log.Printf("Start Server on port %s in %s mode", DefaultPort, env)
	if err := http.ListenAndServe(":"+DefaultPort, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func authRouter(userService *ports.UserService, sessionService *ports.SessionService) http.Handler {
	r := chi.NewRouter()
	authHandler := httpadapter.NewAuthHandler(userService, sessionService)
	loginLimiter := middleware.NewLoginLimiter()
	r.With(loginLimiter.Handle).Post("/login", authHandler.Login)
	r.Post("/logout", authHandler.Logout)
	return r
}

func apiRouter(env string, sessionService *ports.SessionService, budgetService *ports.BudgetService, budgetGroupService *ports.BudgetGroupService, walletService *ports.WalletService, depotService *ports.DepotService, transactionService *ports.TransactionService, portfolioService *ports.PortfolioService, tradeService *ports.TradeService, userService *ports.UserService, billService *ports.BillService, incomeService *ports.IncomeService, debtService *ports.DebtService, pensionService *ports.PensionService, assetService *ports.AssetService, goalService *ports.GoalService, tagService *ports.TagService, importService *ports.ImportService, stockService *ports.StockService, scenarioService *ports.ScenarioService) http.Handler {
	r := chi.NewRouter()

	// Middleware
	if env == EnvDemo {
		demoMiddleware := middleware.NewDemoMiddleware()
		r.Use(demoMiddleware.Handle)
	} else {
		authMiddleware := middleware.NewAuthMiddleware(sessionService)
		r.Use(authMiddleware.Handle)
	}

	// Handlers
	budgetHandler := httpadapter.NewBudgetHandler(budgetService)
	budgetGroupHandler := httpadapter.NewBudgetGroupHandler(budgetGroupService)
	walletHandler := httpadapter.NewWalletHandler(walletService)
	depotHandler := httpadapter.NewDepotHandler(depotService)
	transactionHandler := httpadapter.NewTransactionHandler(*transactionService, *importService)
	portfolioHandler := httpadapter.NewPortfolioHandler(*portfolioService)
	tradeHandler := httpadapter.NewTradeHandler(*tradeService)
	userHandler := httpadapter.NewUserHandler(userService)
	billHandler := httpadapter.NewBillHandler(*billService)
	incomeHandler := httpadapter.NewIncomeHandler(*incomeService)
	debtHandler := httpadapter.NewDebtHandler(*debtService)
	pensionHandler := httpadapter.NewPensionHandler(*pensionService)
	assetHandler := httpadapter.NewAssetHandler(*assetService)
	goalHandler := httpadapter.NewGoalHandler(*goalService)
	tagHandler := httpadapter.NewTagHandler(*tagService)
	stockHandler := httpadapter.NewStockHandler(*stockService)
	scenarioHandler := httpadapter.NewScenarioHandler(*scenarioService)

	// Routes
	r.Get("/users/me", userHandler.GetUser)
	r.Patch("/users/me", userHandler.UpdateUser)

	r.Get("/budgets", budgetHandler.GetBudgets)
	r.Get("/budgets/{id}", budgetHandler.GetBudget)
	r.Get("/budgets/{id}/insights", budgetHandler.GetBudgetInsights)
	r.Post("/budgets", budgetHandler.CreateBudget)
	r.Put("/budgets/{id}", budgetHandler.UpdateBudget)
	r.Delete("/budgets/{id}", budgetHandler.DeleteBudget)
	r.Post("/budgets/transfer", budgetHandler.Transfer)
	r.Put("/budgets/order", budgetHandler.ReorderBudgets)
	r.Patch("/budgets/{id}/visibility", budgetHandler.SetBudgetVisibility)
	r.Post("/budgets/recalculate", budgetHandler.RecalculateBudgetBalances)

	r.Get("/budget-groups", budgetGroupHandler.GetBudgetGroups)
	r.Post("/budget-groups", budgetGroupHandler.CreateBudgetGroup)
	r.Put("/budget-groups/{id}", budgetGroupHandler.UpdateBudgetGroup)
	r.Delete("/budget-groups/{id}", budgetGroupHandler.DeleteBudgetGroup)

	r.Get("/wallets", walletHandler.GetWallets)
	r.Get("/wallets/{id}", walletHandler.GetWallet)
	r.Post("/wallets", walletHandler.CreateWallet)
	r.Put("/wallets/order", walletHandler.ReorderWallets)
	r.Put("/wallets/{id}", walletHandler.UpdateWallet)
	r.Delete("/wallets/{id}", walletHandler.DeleteWallet)
	r.Post("/wallets/recalculate", walletHandler.RecalculateWalletBalances)

	r.Get("/depots", depotHandler.GetDepots)
	r.Get("/depots/{id}", depotHandler.GetDepot)
	r.Post("/depots", depotHandler.CreateDepot)
	r.Put("/depots/order", depotHandler.ReorderDepots)
	r.Put("/depots/{id}", depotHandler.UpdateDepot)
	r.Delete("/depots/{id}", depotHandler.DeleteDepot)

	r.Get("/transactions", transactionHandler.GetTransactions)
	r.Get("/transactions/search", transactionHandler.SearchTransactions)
	r.Get("/transactions/{id}", transactionHandler.GetTransaction)
	r.Post("/transactions", transactionHandler.CreateTransaction)
	r.Post("/transactions/transfer", transactionHandler.Transfer)
	r.Post("/transactions/bulk", transactionHandler.BulkUpdate)
	r.Put("/transactions/{id}", transactionHandler.UpdateTransaction)
	r.Delete("/transactions/{id}", transactionHandler.DeleteTransaction)
	r.Post("/transactions/import", transactionHandler.ImportTransactions)
	r.Post("/transactions/import/testdata", transactionHandler.ImportTestData)
	r.Delete("/users/me/data", transactionHandler.DeleteAllUserData)

	r.Get("/depots/{id}/portfolio", portfolioHandler.GetPortfolio)
	r.Get("/depots/{id}/trades", portfolioHandler.GetTrades)
	r.Get("/portfolio/owned-stocks", portfolioHandler.GetOwnedStocks)
	r.Post("/portfolio/refresh-stale-prices", portfolioHandler.RefreshStaleStockPrices)
	r.Post("/depots/{id}/trades", tradeHandler.CreateTrade)
	r.Put("/trades/{id}", tradeHandler.UpdateTrade)
	r.Delete("/trades/{id}", tradeHandler.DeleteTrade)
	r.Post("/depots/{id}/prepaid-taxes", tradeHandler.CreatePrepaidTax)
	r.Delete("/prepaid-taxes/{id}", tradeHandler.DeletePrepaidTax)
	r.Post("/depots/{id}/splits", tradeHandler.CreateStockSplit)
	r.Delete("/splits/{id}", tradeHandler.DeleteStockSplit)

	r.Get("/pensions", pensionHandler.GetPensions)
	r.Get("/pensions/{id}", pensionHandler.GetPension)
	r.Post("/pensions", pensionHandler.CreatePension)
	r.Put("/pensions/{id}", pensionHandler.UpdatePension)
	r.Delete("/pensions/{id}", pensionHandler.DeletePension)

	r.Get("/assets", assetHandler.GetAssets)
	r.Get("/assets/{id}", assetHandler.GetAsset)
	r.Post("/assets", assetHandler.CreateAsset)
	r.Put("/assets/order", assetHandler.ReorderAssets)
	r.Put("/assets/{id}", assetHandler.UpdateAsset)
	r.Delete("/assets/{id}", assetHandler.DeleteAsset)

	r.Get("/goals", goalHandler.GetGoals)
	r.Post("/goals", goalHandler.CreateGoal)
	r.Post("/goals/transfer", goalHandler.Transfer)
	r.Get("/goals/{id}", goalHandler.GetGoal)
	r.Put("/goals/{id}", goalHandler.UpdateGoal)
	r.Delete("/goals/{id}", goalHandler.DeleteGoal)

	r.Get("/tags", tagHandler.GetTags)
	r.Post("/tags", tagHandler.CreateTag)
	r.Put("/tags/{id}", tagHandler.UpdateTag)
	r.Delete("/tags/{id}", tagHandler.DeleteTag)

	r.Get("/bills", billHandler.GetBills)
	r.Get("/bills/{id}", billHandler.GetBill)
	r.Post("/bills", billHandler.CreateBill)
	r.Put("/bills/{id}", billHandler.UpdateBill)
	r.Delete("/bills/{id}", billHandler.DeleteBill)
	r.Post("/bills/{id}/pay", billHandler.PayBill)
	r.Post("/bills/{id}/skip", billHandler.SkipBill)

	r.Get("/incomes", incomeHandler.GetIncomes)
	r.Get("/incomes/{id}", incomeHandler.GetIncome)
	r.Post("/incomes", incomeHandler.CreateIncome)
	r.Put("/incomes/{id}", incomeHandler.UpdateIncome)
	r.Delete("/incomes/{id}", incomeHandler.DeleteIncome)
	r.Post("/incomes/{id}/earn", incomeHandler.EarnIncome)
	r.Post("/incomes/{id}/skip", incomeHandler.SkipIncome)

	r.Get("/debts", debtHandler.GetDebts)
	r.Get("/debts/{id}", debtHandler.GetDebt)
	r.Post("/debts", debtHandler.CreateDebt)
	r.Put("/debts/{id}", debtHandler.UpdateDebt)
	r.Delete("/debts/{id}", debtHandler.DeleteDebt)
	r.Post("/debts/{id}/settle", debtHandler.SettleDebt)
	r.Post("/debts/{id}/pay", debtHandler.PayInstallment)
	r.Post("/debts/{id}/repay", debtHandler.RepayLoan)
	r.Get("/debts/{id}/projection", debtHandler.GetProjection)

	r.Post("/scenarios/compare", scenarioHandler.Compare)

	r.Get("/stocks", stockHandler.GetStocks)
	r.Post("/stocks", stockHandler.CreateStock)
	r.Put("/stocks/{id}", stockHandler.UpdateStock)
	r.Delete("/stocks/{id}", stockHandler.DeleteStock)
	r.Post("/stocks/{id}/refresh", stockHandler.RefreshStockPrice)

	return r
}
