package rag

import (
	"context"
	"fmt"
	"log"

	"github.com/ollama/ollama/api"
	pb "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"example/llm-with-vector-db/data"
)

type RAG struct {
	ollama *api.Client
	points pb.PointsClient
}

var trueValue = true

func NewRAG() *RAG {

	ollamaClient, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	conn, err := grpc.Dial(
		"localhost:6334",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatal(err)
	}

	pointsClient := pb.NewPointsClient(conn)
	collectionsClient := pb.NewCollectionsClient(conn)

	// create collection if not exists
	_, err = collectionsClient.Create(context.Background(), &pb.CreateCollection{
		CollectionName: "docs",
		VectorsConfig: &pb.VectorsConfig{
			Config: &pb.VectorsConfig_Params{
				Params: &pb.VectorParams{
					Size:     768,
					Distance: pb.Distance_Cosine,
				},
			},
		},
	})

	if err != nil {
		log.Printf("collection may already exist: %v\n", err)
	}

	return &RAG{
		ollama: ollamaClient,
		points: pointsClient,
	}
}

func (rag *RAG) IndexDocuments() {

	for i, document := range data.Documents {

		fmt.Printf("Indexing: %q...\n", document)
		vector32 := rag.Embed(document)

		_, err := rag.points.Upsert(
			context.Background(),
			&pb.UpsertPoints{
				CollectionName: "docs",
				Points: []*pb.PointStruct{
					{
						Id: &pb.PointId{
							PointIdOptions: &pb.PointId_Num{
								Num: uint64(i),
							},
						},
						Payload: map[string]*pb.Value{
							"text": {
								Kind: &pb.Value_StringValue{
									StringValue: document,
								},
							},
						},
						Vectors: &pb.Vectors{
							VectorsOptions: &pb.Vectors_Vector{
								Vector: &pb.Vector{
									Data: vector32,
								},
							},
						},
					},
				},
				Wait: &trueValue,
			},
		)

		if err != nil {
			log.Printf("upsert error: %v\n", err)
		}
	}
}
