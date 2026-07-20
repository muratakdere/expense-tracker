package dto

type DashboardResponse struct {
	TotalIncome        string                    `json:"total_income"`
	TotalExpense       string                    `json:"total_expense"`
	NetBalance         string                    `json:"net_balance"`
	RecentTransactions []TransactionResponse     `json:"recent_transactions"`
	ExpenseByCategory  []CategoryExpenseResponse `json:"expense_by_category"`
	MonthlySummary     []MonthlySummaryResponse  `json:"monthly_summary"`
}

type DashboardDataResponse struct {
	Data DashboardResponse `json:"data"`
}

type CategoryExpenseResponse struct {
	CategoryID   uint64 `json:"category_id"`
	CategoryName string `json:"category_name"`
	Total        string `json:"total"`
}

type MonthlySummaryResponse struct {
	Month   string `json:"month"`
	Income  string `json:"income"`
	Expense string `json:"expense"`
	Net     string `json:"net"`
}
