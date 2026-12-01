---
id: genai-agentic-004
slug: rag-and-embeddings
title: RAG & embeddings
topic: genai-agentic
format: quiz
level: mid
tags: [rag, embeddings, vector-search, retrieval]
estimated_minutes: 3
questions:
  - prompt: Which similarity measure is most commonly used to compare text embeddings?
    kind: short
    answer: "cosine similarity"
    accept: ["cosine", "cosine distance", "dot product"]
    explanation: >-
      Cosine similarity compares the direction of two vectors and ignores their length. Many
      embedding models return normalised vectors, in which case the dot product gives the same
      ranking and is cheaper.
  - prompt: Users search for an error code like "ERR_4021" and vector search returns loosely related pages. What usually fixes it?
    kind: mcq
    options:
      - "Hybrid search: combine keyword (BM25) and vector results"
      - "A larger embedding model"
      - "Higher temperature when generating"
      - "Smaller chunks only"
    answer: "Hybrid search: combine keyword (BM25) and vector results"
    explanation: >-
      Embeddings capture meaning but are weak at exact rare tokens like codes, ids and names. Keyword
      search is strong exactly there. Merging both result lists (e.g. with reciprocal rank fusion)
      and then reranking covers both kinds of query.
  - prompt: What does a cross-encoder reranker add after the first retrieval step?
    kind: mcq
    options:
      - "It scores each query-passage pair together for more accurate ordering of the top results"
      - "It generates the final answer"
      - "It creates embeddings faster"
      - "It removes the need for a vector index"
    answer: "It scores each query-passage pair together for more accurate ordering of the top results"
    explanation: >-
      Bi-encoders embed queries and documents separately, which is fast but approximate. A
      cross-encoder reads the query and passage together, which is much more accurate but too slow
      for the whole corpus, so it reranks only the top 50–100 candidates.
  - prompt: Why do RAG systems split documents into chunks instead of embedding whole documents?
    kind: mcq
    options:
      - "One vector for a long document blurs many topics, and retrieved text must fit the context budget"
      - "Embedding models can only read one sentence"
      - "Chunks are required by every vector database"
      - "Whole documents can't be stored in a database"
    answer: "One vector for a long document blurs many topics, and retrieved text must fit the context budget"
    explanation: >-
      A single embedding for a 30-page document averages its topics, so specific questions match
      poorly. Chunks of a few hundred tokens, split on headings with some overlap, retrieve precise
      passages and leave room in the prompt for several of them.
  - prompt: The assistant answers fluently but cites the wrong policy. What should you measure first to find out why?
    kind: mcq
    options:
      - "Retrieval quality: was the right passage in the retrieved context at all?"
      - "The model's temperature"
      - "Total token usage"
      - "Response latency"
    answer: "Retrieval quality: was the right passage in the retrieved context at all?"
    explanation: >-
      Evaluate retrieval and generation separately. If the right passage wasn't retrieved (low
      recall@k), no prompt change will help. If it was retrieved but the answer is still wrong, the
      problem is grounding or the prompt.
---

How retrieval works, and why it fails.
