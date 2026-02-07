package middleware

import "net/http"

func Chain(handler http.Handler) http.Handler {
	handler = ErrorHandlingMiddleware(handler)
	handler = CORSMiddleware(handler)
	handler = LoggingMiddleware(handler)
	return handler
}
