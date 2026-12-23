package httpapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"hoopagate/internal/domain"
	"hoopagate/internal/engine"
	"hoopagate/internal/examples"
	"hoopagate/internal/jsonx"
	"hoopagate/internal/query"
)

type server struct {
	engine   *engine.Engine
	registry *domain.Registry
	examples examples.Set
}

func NewHandler(e *engine.Engine, registry *domain.Registry, set examples.Set, static fs.FS) http.Handler {
	s := &server{e, registry, set}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(static))
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /graphs", s.graphs)
	mux.HandleFunc("GET /graphs/{graph}/schema", s.schema)
	mux.HandleFunc("GET /graphs/{graph}/examples", s.examplesList)
	mux.HandleFunc("POST /graphs/{graph}/translate", s.translate)
	mux.HandleFunc("POST /graphs/{graph}/query", s.query)

	return logged(mux)
}

type requestIDKey struct{}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := newUUID()
		started := time.Now()
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}

		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))

		level := slog.LevelInfo
		if r.URL.Path == "/healthz" {
			level = slog.LevelDebug
		}

		slog.Log(r.Context(), level, "request", "request_id", id, "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration_ms", time.Since(started).Milliseconds())
	})
}

func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey{}).(string)

	return id
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.engine.Ping(ctx); err != nil {
		slog.Error("healthcheck", "request_id", requestID(r), "error", err)
		writeError(w, http.StatusServiceUnavailable, "База данных недоступна")

		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type graphInfo struct {
	Graph       string   `json:"graph"`
	Description string   `json:"description"`
	MaxHops     int      `json:"max_hops"`
	Vertices    []string `json:"vertices"`
	Edges       []string `json:"edges"`
}

func (s *server) graphs(w http.ResponseWriter, r *http.Request) {
	all := s.registry.All()
	list := make([]graphInfo, len(all))

	for i, d := range all {
		list[i] = graphInfo{d.Graph, d.Description, d.MaxHops, d.Labels(), d.EdgeLabels()}
	}

	writeJSON(w, http.StatusOK, list)
}

func (s *server) schema(w http.ResponseWriter, r *http.Request) {
	d, ok := s.registry.Get(r.PathValue("graph"))
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("%v: %q", engine.ErrUnknownGraph, r.PathValue("graph")))
		return
	}

	writeJSON(w, http.StatusOK, d.Schema())
}

func (s *server) examplesList(w http.ResponseWriter, r *http.Request) {
	graph := r.PathValue("graph")

	if _, ok := s.registry.Get(graph); !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("%v: %q", engine.ErrUnknownGraph, graph))
		return
	}

	list := s.examples[graph]
	if list == nil {
		list = []examples.Example{}
	}

	writeJSON(w, http.StatusOK, list)
}

func (s *server) translate(w http.ResponseWriter, r *http.Request) {
	raw, ok := readBody(w, r)
	if !ok {
		return
	}

	t, err := s.engine.Translate(r.PathValue("graph"), raw)
	if err != nil {
		writeFailure(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, struct {
		Cypher string     `json:"cypher"`
		SQL    string     `json:"sql"`
		Params *jsonx.Map `json:"params"`
	}{t.Statement.Text, t.SQL, t.Statement.Params})
}

func (s *server) query(w http.ResponseWriter, r *http.Request) {
	raw, ok := readBody(w, r)
	if !ok {
		return
	}

	results, err := s.engine.Query(r.Context(), r.PathValue("graph"), raw)
	if err != nil {
		writeFailure(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, struct {
		QueryID string       `json:"query_id"`
		Results []*jsonx.Map `json:"results"`
	}{requestID(r), results})
}

func readBody(w http.ResponseWriter, r *http.Request) (any, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "Размер запроса превышает 1 МиБ")
		} else {
			writeError(w, http.StatusBadRequest, "Не удалось прочитать тело запроса")
		}
		return nil, false
	}

	raw, err := jsonx.Decode(body)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "тело запроса: "+err.Error())
		return nil, false
	}

	return raw, true
}

func writeFailure(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *query.InvalidError

	switch {
	case errors.Is(err, engine.ErrUnknownGraph):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.As(err, &invalid):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		slog.Warn("превышено время запроса", "request_id", requestID(r), "error", err)
		writeError(w, http.StatusGatewayTimeout, "Запрос не уложился в отведённое время")
	default:
		slog.Error("сбой выполнения", "request_id", requestID(r), "error", err)
		writeError(w, http.StatusBadGateway, "Не удалось выполнить запрос к базе данных")
	}
}

func writeError(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]string{"detail": detail})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	data, err := jsonx.Marshal(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}

func newUUID() string {
	var id [16]byte

	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:])
}
