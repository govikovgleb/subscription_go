package router

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/govikovgleb/subscription_go/docs"
	"github.com/govikovgleb/subscription_go/internal/config"
	"github.com/govikovgleb/subscription_go/internal/handlers"
	"github.com/govikovgleb/subscription_go/internal/middleware"
)

func New(subscriptionHandler *handlers.SubscriptionHandler, cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	// register summary before {id} so it is not treated as an id
	mux.HandleFunc("GET /api/v1/subscriptions/summary", subscriptionHandler.GetSummary)
	mux.HandleFunc("GET /api/v1/subscriptions", subscriptionHandler.List)
	mux.HandleFunc("POST /api/v1/subscriptions", subscriptionHandler.Create)
	mux.HandleFunc("GET /api/v1/subscriptions/{id}", subscriptionHandler.GetByID)
	mux.HandleFunc("PUT /api/v1/subscriptions/{id}", subscriptionHandler.Update)
	mux.HandleFunc("DELETE /api/v1/subscriptions/{id}", subscriptionHandler.Delete)

	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("http://"+cfg.SwaggerHostOrDefault()+"/swagger/doc.json"),
	))

	return middleware.WithDefaults(mux)
}
