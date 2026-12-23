package github_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/github"
)

// GitHub sends a download on to an address signed for whoever has it. When that fails, the error, which
// goes to a public log, names the host and not the signature.
func TestDownloadKeepsTheSignatureOutOfItsError(t *testing.T) {
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	srv := httptest.NewServer(http.RedirectHandler(gone.URL+"/artifact.zip?sig=signature", http.StatusFound))
	defer srv.Close()
	_, err := github.Download(func(name string) string { return map[string]string{"GITHUB_API_URL": srv.URL}[name] }, "/zip")
	if err == nil || strings.Contains(err.Error(), "signature") || !strings.Contains(err.Error(), gone.URL) {
		t.Errorf("error = %v, want one that names %s without the signature", err, gone.URL)
	}
}
