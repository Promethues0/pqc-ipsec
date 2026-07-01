package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Envelope is the uniform API response: {code,data,msg}. code 0 = success.
type Envelope struct {
	Code int    `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

func ok(w http.ResponseWriter, data any) { writeJSON(w, 200, Envelope{0, data, "ok"}) }

func okList(w http.ResponseWriter, list any, total int) {
	writeJSON(w, 200, Envelope{0, map[string]any{"list": list, "total": total}, "ok"})
}

func fail(w http.ResponseWriter, code int, msg string) {
	status := 200
	if code == 401 || code == 403 || code == 404 {
		status = code
	}
	writeJSON(w, status, Envelope{code, nil, msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decode(r *http.Request, dst any) error { return json.NewDecoder(r.Body).Decode(dst) }

// paginate slices items by ?page & ?pageSize (1-based), returning the page + total.
func paginate[T any](r *http.Request, items []T) ([]T, int) {
	total := len(items)
	page := atoiDefault(r.URL.Query().Get("page"), 1)
	size := atoiDefault(r.URL.Query().Get("pageSize"), 10)
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	start := (page - 1) * size
	if start >= total {
		return []T{}, total
	}
	end := start + size
	if end > total {
		end = total
	}
	return items[start:end], total
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}
