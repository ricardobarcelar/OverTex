package assist

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// fakeAPI imita POST /v1/messages e conta as chamadas.
func fakeAPI(t *testing.T, body *map[string]any, hdr *http.Header) (*httptest.Server, *atomic.Int32) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, body)
		*hdr = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",
			"content":[{"type":"text","text":"Use \\textbf{…}."}],"stop_reason":"end_turn","usage":{"input_tokens":3,"output_tokens":4}}`)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func TestS13_CA1_SemChaveNadaSai(t *testing.T) {
	var body map[string]any
	var hdr http.Header
	srv, calls := fakeAPI(t, &body, &hdr)
	a := New(t.TempDir())
	a.BaseURL = srv.URL
	if st := a.Status(); st.Enabled || st.HasKey {
		t.Fatal(st)
	}
	if _, err := a.Ask(context.Background(), "Como faço negrito?", ""); err != ErrDisabled {
		t.Fatal(err)
	}
	// chave sem consentimento também não envia
	a.Configure("sk-teste", false)
	if _, err := a.Ask(context.Background(), "Como faço negrito?", ""); err != ErrDisabled {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatalf("%d chamadas sem consentimento", calls.Load())
	}
}

func TestS13_CA2_EnviaSoOQueFoiMostrado(t *testing.T) {
	var body map[string]any
	var hdr http.Header
	srv, calls := fakeAPI(t, &body, &hdr)
	dir := t.TempDir()
	a := New(dir)
	a.BaseURL = srv.URL
	st, err := a.Configure("sk-teste", true)
	if err != nil || !st.Enabled {
		t.Fatal(st, err)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "assist.json")); fi.Mode().Perm() != 0o600 {
		t.Error("arquivo da chave deve ser privado")
	}
	// trocar consentimento sem reenviar a chave mantém a chave
	if st, _ := a.Configure("", true); !st.HasKey {
		t.Error("chave perdida")
	}
	p := BuildPreview("Como faço negrito?", `\section{A}`)
	ans, err := a.Ask(context.Background(), "Como faço negrito?", `\section{A}`)
	if err != nil || ans.Text != `Use \textbf{…}.` || calls.Load() != 1 {
		t.Fatal(ans, err, calls.Load())
	}
	msgs := body["messages"].([]any)
	content := msgs[0].(map[string]any)["content"].([]any)[0].(map[string]any)["text"]
	if content != p.Message || !strings.Contains(p.Message, "```latex\n\\section{A}\n```") {
		t.Errorf("mensagem enviada difere da prévia: %q", content)
	}
	if body["model"] != Model || body["fallbacks"] != "default" || !strings.Contains(hdr.Get("X-Api-Key")+hdr.Get("Authorization"), "sk-teste") ||
		!strings.Contains(hdr.Get("Anthropic-Beta"), "server-side-fallback") {
		t.Errorf("%v %v", body, hdr)
	}
	if st, _ := a.Disable(); st.HasKey || st.Enabled {
		t.Error(st)
	}
}
