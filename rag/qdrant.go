package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/ollama/ollama/api"
	pb "github.com/qdrant/go-client/qdrant"
)

func (rag *RAG) Search(vector []float32) []string {

	searchResult, err := rag.points.Search(
		context.Background(),
		&pb.SearchPoints{
			CollectionName: "docs",
			Vector:         vector,
			Limit:          6,
			WithPayload: &pb.WithPayloadSelector{
				SelectorOptions: &pb.WithPayloadSelector_Enable{
					Enable: true,
				},
			},
		},
	)

	if err != nil {
		panic(err)
	}

	docs := []string{}

	for _, p := range searchResult.Result {
		docs = append(docs, p.Payload["text"].GetStringValue())
	}

	return docs
}

func (rag *RAG) Ask(question string) string {

	vector := rag.Embed(question)

	docs := rag.Search(vector)

	contextText := strings.Join(docs, "\n")

	prompt := `
Use the following context to answer the question.

Context:
` + contextText + `

Question:
` + question

	response := ""
	fmt.Println(prompt)
	rag.ollama.Chat(
		context.Background(),
		&api.ChatRequest{
			Model: "mixtral",
			Messages: []api.Message{
				{
					Role:    "user",
					Content: prompt,
				},
			},
		},
		func(resp api.ChatResponse) error {
			response += resp.Message.Content
			return nil
		},
	)

	return response
}
