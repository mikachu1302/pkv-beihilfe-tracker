package airead

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/ai"
)

// TestReadLive reads one made-up invoice with the real AI server: the whole
// path – schema, prompt, checks, merge, repair of double-encoded umlauts.
// Only on request (needs the server):
//
//	KI_TEST=1 go test ./internal/airead -run Live -v
//
// Server and model: KI_SERVER, KI_MODEL; the key: LLM_API_KEY or API_KEY.
func TestReadLive(t *testing.T) {
	if os.Getenv("KI_TEST") == "" {
		t.Skip("KI_TEST=1 sends one test invoice to the AI server")
	}
	key := os.Getenv("LLM_API_KEY")
	if key == "" {
		key = os.Getenv("API_KEY")
	}
	c := &ai.Client{URL: envOr("KI_SERVER", ai.DefaultURL), Model: envOr("KI_MODEL", ai.DefaultModel), Key: key}

	jpg, err := os.ReadFile("testdata/rechnung.jpg")
	if err != nil {
		t.Fatal(err)
	}
	page := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpg)
	r, err := Read(t.Context(), c, Input{Pages: []string{page}, Now: time.Now()})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	for _, f := range []struct{ name, got, want string }{
		{"behandler", r.Draft.Provider, "Orthopädie am Marktplatz"},
		{"rechnungsnummer", r.Draft.Reference, "OR-77/2026"},
		{"art", r.AIKind, "invoice"},
	} {
		if f.got != f.want {
			t.Errorf("%s: %q, want %q", f.name, f.got, f.want)
		}
	}
	// 190,00 € as printed, read to cents by the merge.
	if int(r.Draft.Amount) != 19000 {
		t.Errorf("betrag: %d, want 19000", r.Draft.Amount)
	}
	if strings.Contains(r.Draft.Provider, "Ã") {
		t.Errorf("behandler still double-encoded: %q", r.Draft.Provider)
	}
	t.Logf("%s · %s · %d Cent · %d bestätigt · %s", r.Draft.Provider, r.Draft.Reference,
		r.Draft.Amount, r.Confirmed, r.Took.Round(time.Millisecond))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
