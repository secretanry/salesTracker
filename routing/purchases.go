package routing

import (
	"base/handlers"
)

func mountTransactionRoutes(r *Route) {
	r.Clear()
	r.Group("/api", func() {
		transactionHandlers := handlers.NewTransactionHandlers()

		r.Post("/transactions", transactionHandlers.CreateTransaction)
		r.Get("/transactions/:id", transactionHandlers.GetTransaction)
		r.Put("/transactions/:id", transactionHandlers.UpdateTransaction)
		r.Delete("/transactions/:id", transactionHandlers.DeleteTransaction)
		r.Get("/transactions", transactionHandlers.ListTransactions)

		r.Get("/analytics", transactionHandlers.GetAnalytics)

		r.Get("/categories", transactionHandlers.GetCategories)
		r.Get("/export/csv", transactionHandlers.ExportCSV)
	})
}
