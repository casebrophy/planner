# Inbox System (Frontend)

> Every capture lands here whole. Claude suggests the tasks and notes in it, and the user accepts, changes or ignores that. Nothing is created without a tap. Backed by `raw_inputs` with status `inbox`, see rawinput-backend.md.

## File Map

- `views/InboxView.vue` — **InboxView** — route `/inbox` (the start page); capture box, list, undo bar, pagination
- `components/inbox/InboxCapture.vue` — **InboxCapture** — text box, Record, Upload audio, and recordings that are still waiting to upload
- `components/inbox/InboxItem.vue` — **InboxItem** — one capture with its player and its task, note and text forms; props `item`, `busy`; emits `file(FileRequest)`, `update(content)`, `transcribe`, `discard`
- `components/inbox/InboxSuggestion.vue` — **InboxSuggestion** — suggested items with checkboxes and inline editing; emits `accept(items)`, `suggest`. Edits last until the suggested items really change, since the Inbox refetches while it waits
- `composables/useRecorder.ts` — **useRecorder** — microphone recording; hands over the audio however the recording ends, unless cancelled
- `stores/recordingStore.ts` — **useRecordingStore** — holds recordings until the server has them; `AppShell` loads leftovers and retries on every poll
- `services/recordingStorage.ts` — IndexedDB copy of those recordings
- `services/recordingService.ts` — `upload`, `transcribe`, `audioUrl`
- `components/shared/RecordingPlayer.vue`, `components/shared/SourceRecording.vue` — the player, and the player for the recording a task or note came from
- `stores/inboxStore.ts` — **useInboxStore** — `items`, `total`, `page`, `lastDiscarded`; `fetchList`, `setPage`, `capture`, `updateContent`, `transcribeAgain`, `accept`, `suggestAgain`, `file`, `discard`, `undoDiscard`
- `services/rawinputService.ts` — `capture`, `file`, `discard`, `restore`, `list({ status, search })`
- `types/rawinput.ts` — **FileRequest**, **FileResult**
- `__tests__/stores/inboxStore.test.ts`, `__tests__/views/InboxView.test.ts`

## Impact Callouts

### ⚠ inboxStore.total
Read by `AppSidebar`, `MobileTabBar` (badge) and `TodayView` (link). `AppShell` fetches and polls it on every screen.

### ⚠ keep
`keep: true` creates the task or note and leaves the item in the Inbox, for a capture that holds more than one thing.

### ⚠ Recording needs https
Browsers only offer the microphone on https and localhost. Uploading a file works everywhere.

### ⚠ Upload ids
The browser picks the recording's id before uploading, so a retry after a lost answer doesn't make a second item.

### ⚠ Failed saves
The capture box keeps its text until the server has confirmed the save.
