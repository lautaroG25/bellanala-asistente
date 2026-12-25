package embeddings

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRespetaElOrdenDeLosTextos(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"data":[{"index":1,"embedding":[2]},{"index":0,"embedding":[1]}]}`))
	}))
	defer servidor.Close()

	v, err := Nuevo(servidor.URL+"/v1", "modelo").Embeber(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if v[0][0] != 1 || v[1][0] != 2 {
		t.Errorf("vectores = %v", v)
	}
}
