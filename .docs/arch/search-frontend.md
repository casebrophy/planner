# Search System (Frontend)

> One search box over tasks, notes and Inbox items, including archived tasks and notes. Matching happens on the server (`search` and `include_archived` query parameters), so results are not limited to what a list has loaded.

## File Map

- `views/SearchView.vue` — **SearchView** — route `/search`; sections for Inbox, Tasks and Notes
- `composables/useSearch.ts` — **useSearch** — `{ query, loading, hasSearched, tasks, notes, inboxItems, totals, totalResults, search }`; 2-character minimum, 50 results per kind, ignores answers to older searches
- `components/shared/SearchBar.vue` — debounced input, see shared-frontend.md
- `__tests__/composables/useSearch.test.ts`, `__tests__/views/SearchView.test.ts`

## Notes

- Archived results carry an "Archived" label on the card. Opening one offers Restore.
- Matching is by text. Meaning-based search exists on the backend (embedding-backend.md) and is not used here yet.
