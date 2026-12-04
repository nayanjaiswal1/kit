package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbedder_OrderBatchingAndErrors(t *testing.T) {
	fail := false
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if fail {
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"error":{"message":"slow down"}}`)
			return
		}
		var req embedRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || r.URL.Path != "/embeddings" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("bad request: path=%s err=%v", r.URL.Path, err)
		}
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(req.Input))
		for i := range req.Input {
			var n float32
			fmt.Sscan(req.Input[i], &n)
			data[len(req.Input)-1-i] = item{Index: i, Embedding: []float32{n}}
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer srv.Close()

	texts := make([]string, embedMaxInputs+5)
	for i := range texts {
		texts[i] = fmt.Sprint(i)
	}
	e := NewEmbedder(srv.URL+"/", "k", "m", 0)
	vecs, err := e.Embed(context.Background(), texts)
	if err != nil || len(vecs) != len(texts) || requests != 2 {
		t.Fatalf("Embed: err=%v vectors=%d requests=%d, want %d vectors in 2 requests", err, len(vecs), requests, len(texts))
	}
	for i, v := range vecs {
		if v[0] != float32(i) {
			t.Fatalf("vector %d belongs to text %v", i, v[0])
		}
	}

	fail = true
	if _, err := e.Embed(context.Background(), texts[:1]); err == nil {
		t.Error("upstream 429 must be an error")
	}
	if NewEmbedder("", "k", "m", 0) != nil {
		t.Error("no base URL must disable the embedder")
	}
}
