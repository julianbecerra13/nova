package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

func timeoutCtx(r *http.Request, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), d)
}

func queryInt(r *http.Request, key string, fallback int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	return fallback
}

func pathInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
