# Search Domain Architecture (Backend)

> Search tasks and notes by meaning, and answer questions from them. Text search stays in the task, note and rawinput domains.

## File Map

```
business/domain/searchbus/
  searchbus.go        # Related, Ask, Storer and Answerer interfaces
  model.go            # Item, Answer, Reply
  keywords.go         # question words minus stop words
  prompt.go           # masked, numbered, budgeted prompt
  claudeanswer/       # Answerer over claudecli (Direct, JSON schema)
  stores/searchdb/    # SQL over tasks, notes and embeddings
app/domain/searchapp/ # handlers, DTOs, routes; tests/searchapi
```

## Routes

| Route | Response |
|-------|----------|
| `GET /api/v1/search/related?q=&limit=` | `{items:[{kind,id,title,snippet,archived,similarity}]}`, limit 10 by default, at most 25 |
| `POST /api/v1/search/ask` `{question}` | `{answer, found, sources:[item]}` |

Questions and queries are limited to 500 characters. Archived items are included.

## Behaviour

- **Related:** nearest by cosine similarity, at least `MinSimilarity` (0.4, not yet tuned on real data). No embedder, or Ollama not answering within 20s: empty list.
- **Ask retrieval:** matches by meaning and by keyword (any word, at a word start, more words rank higher), taken in turn, at most 15. Prompt text is capped at 2000 characters per field and 12000 in total.
- **Prompt:** items are a JSON array, declared to be data and not instructions. Phone numbers and the like are replaced by marks (`sanitize.Masker`) before the prompt leaves the server, and put back in the answer.
- **Sources:** the item numbers the model returns, ignoring invalid and repeated ones.
- **Nothing retrieved:** a fixed answer with `found: false`, no model call.
- **No model or it fails:** `errs.Unavailable` (503).

## Wiring

`mux.Config.EmbeddingBus` and `mux.Config.Answerer` (both may be nil). `main.go` sets the answerer only when `PLANNER_SIDECAR_URL` is set.
