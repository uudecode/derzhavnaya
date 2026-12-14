package translation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTranslatorAliasOmitsSamplingParameters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]json.RawMessage
		json.NewDecoder(r.Body).Decode(&p)
		if p["temperature"] != nil || p["top_p"] != nil || p["max_tokens"] != nil || p["max_completion_tokens"] == nil || string(p["model"]) != `"derzhavnaya-translator"` {
			t.Errorf("incompatible request: %s", p)
		}
		writeCompletion(w, "Translation")
	}))
	defer server.Close()
	c := LiteLLMClient{url: server.URL, model: "derzhavnaya-translator", client: server.Client()}
	if _, e := c.complete(context.Background(), "en", "translate", []LLMMessage{{Role: "user", Content: "Текст"}}, nil); e != nil {
		t.Fatal(e)
	}
}
