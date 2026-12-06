package server

import "net/http"

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Only known paths are included; query strings, user input and credentials never enter a notification.
func notificationPath(path string) string {
	switch path {
	case "/v1/health", "/v1/clipboard", "/v1/clipboard/file", "/v1/files", "/v1/history":
		return path
	}
	return "/v1/…"
}
