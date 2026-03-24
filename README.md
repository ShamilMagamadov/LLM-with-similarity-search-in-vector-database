# LLM + Vector Database (RAG) – Go Example

This is a simple project showing how to use a Large Language Model (LLM) together with a vector database (Qdrant) to build a basic Retrieval-Augmented Generation (RAG) system.

The goal is to demonstrate practical understanding of:
- Embeddings
- Vector search
- LLM prompting
- End-to-end RAG flow

---

## What it does

- Indexes a small set of documents
- Converts them into embeddings using an embedding model
- Stores them in the vector database Qdrant
- Takes a user question from the terminal
- Finds the most relevant documents using similarity search
- Sends the context + question to an LLM
- Returns an answer

---

## Tech stack

- Go
- Ollama
  - nomic-embed-text (embeddings)
  - mixtral (LLM)
- Qdrant (vector database)

---

## Setup

### 1. Install Ollama

https://ollama.com

Pull models:

```bash
ollama pull nomic-embed-text
ollama pull mixtral
```

### 2. Run Qdrant

```bash
docker run -p 6333:6333 -p 6334:6334 qdrant/qdrant
```

### Run the project

```bash
go run main.go
```

## Credit / Learn more

This example project was inspired by this blog post:

https://vincent.composieux.fr/article/llm-with-ollama-and-similarity-search-with-qdrant-vector-database

Thanks to the author for a clear and helpful explanation.

If you want a deeper understanding of how this works, I recommend reading it.