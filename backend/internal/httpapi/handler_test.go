package httpapi

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

func TestReadBodyFailure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		body   io.Reader
		status int
	}{
		{"interrupted", iotest.ErrReader(io.ErrUnexpectedEOF), http.StatusBadRequest},
		{"oversized", strings.NewReader(strings.Repeat("x", 1<<20+1)), http.StatusRequestEntityTooLarge},
		{"invalid JSON", strings.NewReader("{"), http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/", tc.body)
			_, ok := readBody(w, r)
			require.False(t, ok)
			require.Equal(t, tc.status, w.Code)
		})
	}
}

func TestWriteFailureHidesDatabaseDetails(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	writeFailure(w, r, errors.New("internal-db-host"))
	require.Equal(t, http.StatusBadGateway, w.Code)
	require.NotContains(t, w.Body.String(), "internal-db-host")
}
