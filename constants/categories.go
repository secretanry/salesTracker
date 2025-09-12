package constants

var TransactionCategories = []string{
	"Salary",
	"Freelance",
	"Investment",
	"Bonus",
	"Consulting",
	"Rental Income",
	"Dividends",
	"Interest",
	"Other Income",
	"Food & Dining",
	"Groceries",
	"Restaurants",
	"Coffee & Snacks",
	"Transportation",
	"Gas",
	"Public Transport",
	"Car Maintenance",
	"Parking",
	"Rideshare",
	"Housing",
	"Rent",
	"Mortgage",
	"Utilities",
	"Electricity",
	"Water",
	"Internet",
	"Phone",
	"Home Insurance",
	"Property Tax",
	"Healthcare",
	"Medical",
	"Dental",
	"Pharmacy",
	"Health Insurance",
	"Entertainment",
	"Movies",
	"Streaming",
	"Games",
	"Books",
	"Music",
	"Sports",
	"Hobbies",
	"Shopping",
	"Clothing",
	"Electronics",
	"Home & Garden",
	"Personal Care",
	"Education",
	"Tuition",
	"Books & Supplies",
	"Online Courses",
	"Training",
	"Travel",
	"Flights",
	"Hotels",
	"Vacation",
	"Business Travel",
	"Insurance",
	"Auto Insurance",
	"Life Insurance",
	"Disability Insurance",
	"Savings & Investments",
	"Emergency Fund",
	"Retirement",
	"Stocks",
	"Bonds",
	"Mutual Funds",
	"Debt Payments",
	"Credit Cards",
	"Student Loans",
	"Personal Loans",
	"Charity & Donations",
	"Religious",
	"Non-profit",
	"Political",
	"Business",
	"Office Supplies",
	"Professional Services",
	"Marketing",
	"Software",
	"Other",
	"Miscellaneous",
}

func GetCategories() []string {
	return TransactionCategories
}

func IsValidCategory(category string) bool {
	for _, validCategory := range TransactionCategories {
		if validCategory == category {
			return true
		}
	}
	return false
}

func GetIncomeCategories() []string {
	incomeCategories := []string{}
	for _, category := range TransactionCategories {
		if isIncomeCategory(category) {
			incomeCategories = append(incomeCategories, category)
		}
	}
	return incomeCategories
}

func GetExpenseCategories() []string {
	expenseCategories := []string{}
	for _, category := range TransactionCategories {
		if !isIncomeCategory(category) {
			expenseCategories = append(expenseCategories, category)
		}
	}
	return expenseCategories
}

func isIncomeCategory(category string) bool {
	incomeKeywords := []string{
		"Salary", "Freelance", "Investment", "Bonus", "Consulting",
		"Rental Income", "Dividends", "Interest", "Other Income",
	}

	for _, keyword := range incomeKeywords {
		if category == keyword {
			return true
		}
	}
	return false
}
