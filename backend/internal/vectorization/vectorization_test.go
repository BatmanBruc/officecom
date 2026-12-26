package vectorization

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbed(t *testing.T) {
	var gotPath string
	var gotMethod string
	var gotRequest embeddingsRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		if err := json.NewDecoder(r.Body).Decode(&gotRequest); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.25,0.5,0.75]}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-model")
	vector, err := client.Embed(context.Background(), "  тестовый текст  ")
	if err != nil {
		t.Fatalf("Embed() error = %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/" {
		t.Fatalf("path = %q, want /", gotPath)
	}
	if gotRequest.Model != "test-model" {
		t.Fatalf("model = %q, want test-model", gotRequest.Model)
	}
	if gotRequest.Input != "тестовый текст" {
		t.Fatalf("input = %q, want trimmed text", gotRequest.Input)
	}
	if len(vector) != 3 || vector[0] != 0.25 || vector[2] != 0.75 {
		t.Fatalf("vector = %v", vector)
	}
}

func TestEmbedRejectsEmptyText(t *testing.T) {
	client := NewClient("http://127.0.0.1:1", "")
	if _, err := client.Embed(context.Background(), "   "); err == nil {
		t.Fatal("Embed() error = nil, want validation error")
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name  string
		left  []float32
		right []float32
		want  float64
	}{
		{name: "identical", left: []float32{1, 2, 3}, right: []float32{1, 2, 3}, want: 1},
		{name: "orthogonal", left: []float32{1, 0}, right: []float32{0, 1}, want: 0},
		{name: "opposite", left: []float32{1, 0}, right: []float32{-1, 0}, want: -1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := CompareVectors(test.left, test.right)
			if err != nil {
				t.Fatalf("CompareVectors() error = %v", err)
			}
			if math.Abs(got-test.want) > 1e-9 {
				t.Fatalf("similarity = %v, want %v", got, test.want)
			}
		})
	}
}

func TestCosineSimilarityValidation(t *testing.T) {
	if _, err := CosineSimilarity([]float32{1}, []float32{1, 2}); err == nil {
		t.Fatal("dimension mismatch error = nil")
	}
	if _, err := CosineSimilarity(nil, []float32{1}); err == nil {
		t.Fatal("empty vector error = nil")
	}
	if _, err := CosineSimilarity([]float32{0, 0}, []float32{1, 2}); err == nil {
		t.Fatal("zero vector error = nil")
	}
}
