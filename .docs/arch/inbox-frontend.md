# Inbox System (Frontend)

> Every capture lands here whole. The user turns it into a task, keeps it as a note, or deletes it. Nothing is split or sorted automatically. Backed by `raw_inputs` with status `inbox`, see rawinput-backend.md.

## File Map

- `views/InboxView.vue` — **InboxView** — route `/inbox` (the start page); capture box, list, undo bar, pagination
- `components/inbox/InboxItem.vue` — **InboxItem** — one capture with its task and note forms; props `item`, `busy`; emits `file(FileRequest)`, `discard`
- `stores/inboxStore.ts` — **useInboxStore** — `items`, `total`, `page`, `lastDiscarded`; `fetchList`, `setPage`, `capture`, `file`, `discard`, `undoDiscard`
- `services/rawinputService.ts` — `capture`, `file`, `discard`, `restore`, `list({ status, search })`
- `types/rawinput.ts` — **FileRequest**, **FileResult**
- `__tests__/stores/inboxStore.test.ts`, `__tests__/views/InboxView.test.ts`

## Impact Callouts

### ⚠ inboxStore.total
Read by `AppSidebar`, `MobileTabBar` (badge) and `TodayView` (link). `AppShell` fetches and polls it on every screen.

### ⚠ keep
`keep: true` creates the task or note and leaves the item in the Inbox, for a capture that holds more than one thing.

### ⚠ Failed saves
The capture box keeps its text until the server has confirmed the save.
