# Search System (Frontend)

> One search box over tasks, notes and Inbox items, including archived tasks and notes. Text matching happens on the server (`search` and `include_archived` query parameters). Ask answers a question from tasks and notes, and Related lists items found by meaning (search-backend.md).

## File Map

- `views/SearchView.vue`: **SearchView**: route `/search`; Ask button, answer with sources, sections for Inbox, Tasks, Notes and Related
- `composables/useSearch.ts`: **useSearch**: `{ query, loading, hasSearched, tasks, notes, inboxItems, totals, totalResults, relatedItems, search }`; 2-character minimum, 50 results per kind, ignores answers to older searches
- `composables/useAsk.ts`: `{ asking, result, errorMessage, ask }`; the answer is dropped when the query changes; a 503 means answering is unavailable
- `components/search/SearchItemList.vue`: cards for sources and related items; emits `open`
- `services/searchService.ts`, `types/search.ts`
- `components/shared/SearchBar.vue`: debounced input; Enter emits `submit`, `flush()` publishes typed text at once; see shared-frontend.md
- `__tests__/composables/useSearch.test.ts`, `__tests__/views/SearchView.test.ts`, `__tests__/composables/useAsk.test.ts`

## Notes

- Archived results carry an "Archived" label on the card. Opening one offers Restore.
- Related is requested beside the text search and never delays or fails it. It leaves out items the text results already show.
