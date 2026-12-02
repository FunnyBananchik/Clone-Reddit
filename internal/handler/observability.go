package handler

import (
	"log/slog"
	"net/http"
	"time"
)

func LogRequest(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		method := r.Method
		start := time.Now()
		defer func() {
			logger.Info("Request handled", slog.String("Method", method), slog.String("Path", path), slog.Duration("Duration", time.Since(start)))
		}()
		next.ServeHTTP(w, r)
	})
}

func LogEvents(logger *slog.Logger, level, msg string) {
	switch level {
	case "error":
		logger.Error(msg)
	case "info":
		logger.Info(msg)
	}
}
