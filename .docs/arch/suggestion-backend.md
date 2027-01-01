# Suggestion Backend System

> Claude reads each inbox item once, whole, and suggests the tasks and notes in it. Nothing is created until the user accepts. Replaces the split, classify and clarify pipeline, which stays off behind `PLANNER_FEATURES_AUTOMATION`.

## Flow

```
SuggestionJob → suggestionbus.SuggestNext
    suggestiondb.QueryNextUnread: newest inbox item whose current text hasn't been read
    buildPrompt: capture, when it was made, open task titles, what was already filed from it
    claudesuggest → claudecli (sidecar, direct) → Reply
    toItems: drops what isn't usable → suggestions row
Inbox → POST /raw-inputs/{id}/accept → tasks and notes in one transaction, item leaves the inbox
```

The job finds work by comparing `suggestions.source_text` with `raw_inputs.raw_content`. Every way of capturing is covered without calling anything, and a corrected text is read again.

A failure is retried after 1, 4 and 16 minutes and then hourly, ten tries in all, before the status becomes `failed`.

## File Map

- `business/domain/suggestionbus/suggestionbus.go` — **Business**; interfaces **Storer**, **Suggester**
- `business/domain/suggestionbus/prompt.go` — the prompt. What counts as a task and what as a note is decided here
- `business/domain/suggestionbus/claudesuggest/` — **Suggester** through the sidecar, with the JSON schema
- `business/domain/suggestionbus/stores/suggestiondb/` — `suggestions` table
- `business/types/suggestionstatus/` — `pending`, `done`, `failed`
- `business/sdk/sanitize/mask.go` — **Masker**, hides sensitive numbers from the model and puts them back
- `api/services/planner/jobs/suggestion.go` — **SuggestionJob**
- `app/domain/rawinputapp/` — `suggestion` on inbox items, `accept` and `suggest` handlers
- Tests: `app/domain/rawinputapp/tests/rawinputapi/suggestion_test.go`

## Routes

| Method | Path | Notes |
|--------|------|-------|
| POST | /api/v1/raw-inputs/{raw_input_id}/accept | `{items: [{kind, title, description, dueDate, content}]}`; creates all of them or none |
| POST | /api/v1/raw-inputs/{raw_input_id}/suggest | Read the item again |

Inbox items with text carry `suggestion: { status, items }`. It is absent when suggestions are off.

## Impact Callouts

### ⚠ Changing the prompt
Items that were read keep their suggestion. `DELETE FROM suggestions` has the whole inbox read again.

### ⚠ whole
For a note that is the capture as it stands, the model answers `whole: true` instead of repeating the text, and the original is used. Long recordings are neither rewritten nor cut short.

### ⚠ keep
Filing part of an item by hand with `keep` resets its suggestion, and the prompt then lists what was already filed.

## Env Vars

| Variable | Default | Notes |
|----------|---------|-------|
| `PLANNER_FEATURES_SUGGESTIONS` | `true` | Needs `PLANNER_SIDECAR_URL`. Off, items are sorted by hand |
| `PLANNER_CLAUDE_MODELS` | `haiku,sonnet,opus` | The first one reads the captures |
