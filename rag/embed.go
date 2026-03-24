package rag

import (
	"context"
	"log"

	"github.com/ollama/ollama/api"
)

func ConvertFloat64ToFloat32(in []float64) []float32 {
	out := make([]float32, len(in))
	for i, v := range in {
		out[i] = float32(v)
	}
	return out
}

func (rag *RAG) Embed(text string) []float32 {

	resp, err := rag.ollama.Embeddings(
		context.Background(),
		&api.EmbeddingRequest{
			Model:  "nomic-embed-text",
			Prompt: text,
		},
	)

	if err != nil {
		log.Printf("embedding error: %v\n", err)
	}

	vector32 := ConvertFloat64ToFloat32(resp.Embedding)
	return vector32
}
