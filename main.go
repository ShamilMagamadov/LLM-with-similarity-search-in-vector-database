package main

import (
	"bufio"
	"example/llm-with-vector-db/rag"
	"fmt"
	"os"
)

func main() {
	r := rag.NewRAG()
	fmt.Println("Indexing documents...")
	r.IndexDocuments()
	fmt.Println("Indexing complete. Ask a question:")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	question := scanner.Text()
	answer := r.Ask(question)

	fmt.Println("\nAnswer:")
	fmt.Println(answer)
}
