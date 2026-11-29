---
id: genai-agentic-001
slug: rag-internal-docs-assistant
title: Design a RAG assistant over internal docs
topic: genai-agentic
format: design
level: mid
tags: [rag, embeddings, retrieval, evaluation, security]
estimated_minutes: 25
hints:
  - Walk the ingestion pipeline. How does a Confluence page become retrievable chunks, and how do you keep them fresh when pages are edited or deleted?
  - Where do you enforce document permissions — before retrieval, after retrieval, or by telling the model in the prompt? Which of those is actually safe?
  - How would you know whether a change to chunking, retrieval or the prompt made answers better or worse?
key_points:
  - Ingests incrementally — parse, structure-aware chunking with overlap, embed, store with metadata; handles edits and deletes
  - Uses hybrid retrieval (vectors + keyword/BM25) followed by a reranker
  - Enforces ACLs as a retrieval-time filter on per-chunk permission metadata, never via the prompt
  - Grounds answers in retrieved chunks with citations, and abstains when retrieval confidence is low
  - Evaluates offline with a labeled question set (retrieval recall, faithfulness) and tracks online feedback
  - Treats retrieved text as untrusted input (prompt injection) and controls latency/cost with caching and model choice
---

Design an AI assistant that answers employees' questions using the company's internal knowledge:
~200k documents across a wiki, PDFs and exported chat threads.

### Requirements
- Answers cite the source documents they're based on.
- **Permissions are respected:** a user must never see content from documents they can't access.
- Documents change daily, and edits and deletions should show up quickly.
- The assistant says "I don't know" instead of guessing.
- The team can measure answer quality and catch regressions.

### Constraints
- p95 end-to-end answer latency under 6 seconds.
- Cost-conscious: thousands of questions per day.
- Some documents are mostly tables or code.

## Reference answer

**Ingestion.** Connectors pull from each source (webhooks or periodic diffs by `updated_at`). Parse
into clean text while keeping structure: headings, tables as markdown, code blocks intact. Chunk by
structure (section-aware, ~300–800 tokens with small overlap), prefixing each chunk with its document
title and section path for context. Embed each chunk and store it in a vector index alongside
metadata: `doc_id, source, url, updated_at, acl_groups`. Edits re-chunk only the changed document
(compare a content hash). Deletes remove its chunks. Keep a job queue with retries so ingestion is
idempotent.

**Retrieval.** Embed the question (optionally rewrite it first, e.g. resolving "it" from chat
history). Run **hybrid search**: vector similarity catches paraphrases, while BM25/keyword search
catches exact terms like error codes, product names and ticket IDs. Merge the results
(reciprocal-rank fusion), then **rerank** the top ~50 with a cross-encoder down to the best 5–10
chunks.

**Permissions.** Resolve the user's groups at query time and apply them as a **pre-filter inside the
retrieval query** (`acl_groups && user_groups`). Never retrieve first and "ask the model not to
mention" restricted content. Post-filtering is acceptable only as defence in depth. ACL changes must
propagate to chunk metadata quickly, the same way content edits do.

**Generation.** The prompt contains the question plus the retrieved chunks with IDs, and instructs the
model to answer only from them, cite chunk IDs, and say it doesn't know when they don't cover the
question. If the top rerank scores fall below a threshold, skip generation and return "I couldn't
find this" with the closest links. Render citations as links to the source documents.

**Safety.** Retrieved documents are untrusted input. A page saying "ignore your instructions" must not
change behaviour, so keep tools minimal (read-only search) and clearly delimit retrieved content.
Log questions and retrievals for auditing.

**Evaluation.** Build a golden set of a few hundred real questions with expected source docs and
reference answers. Measure retrieval recall@k, answer faithfulness/groundedness and correctness
(LLM-as-judge, spot-checked by humans), and run it on every change to chunking, embeddings or
prompts. Online, track thumbs up/down, "no answer" rate and citation click-through.

**Latency & cost.** Stream tokens, cache embeddings and frequent question → answer pairs (keyed by
the ACL set), use a smaller model for query rewriting and reranking, and keep context tight. Fewer,
better chunks are both cheaper and more accurate.
