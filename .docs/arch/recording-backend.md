# Recording Backend System

> Voice recordings are kept on the server and transcribed there. Uploading creates an inbox item at once. A background job then makes a playback copy and fills in the text. Runs whether or not `PLANNER_FEATURES_AUTOMATION` is on.

## Flow

```
POST /recordings → file on disk + raw_inputs (inbox, empty text) + recordings (pending)
TranscriptionJob → recordingbus.TranscribeNext
    ffmpeg: original → 16 kHz WAV (temporary) and MP3 playback copy
    whisper server: WAV → text
    recordingdb.Complete: transcript, and raw_content if the user hasn't edited it
```

Statuses: `pending` → `done`, or `failed` with a message for the user. A failure is retried after 20s, 80s, 5m and then every 20m, six tries in all. Audio that can't be read fails at once.

## File Map

- `app/domain/recordingapp/` — upload, playback and retry handlers; rejects over 200 MB
- `business/domain/recordingbus/recordingbus.go` — **Business**; interfaces **Storer**, **FileStorer**, **Converter**, **Transcriber**
- `business/domain/recordingbus/stores/recordingdb/` — `recordings` table
- `business/domain/recordingbus/stores/recordingfile/` — audio files in `PLANNER_RECORDINGS_DIR`: `<id>` as uploaded, `<id>.mp3` for playback
- `business/types/recordingstatus/`
- `foundation/ffmpeg/` — **Converter**, needs `ffmpeg` on the PATH
- `foundation/whisperclient/` — **Client** for a whisper.cpp server
- `foundation/web/file.go` — **File**, a response that supports range requests
- `api/services/planner/jobs/transcription.go` — **TranscriptionJob**
- Tests: `app/domain/recordingapp/tests/recordingapi/`

## Routes

| Method | Path | Notes |
|--------|------|-------|
| POST | /api/v1/recordings?id=&recorded_at= | Body is the audio itself, `Content-Type` its type. `id` is an optional UUID chosen by the caller. Repeating it returns the first recording. `recorded_at` (RFC 3339) is for recordings that waited on a device. Also accepts `PLANNER_AUTH_UPLOAD_KEY` |
| GET | /api/v1/recordings/{recording_id}/audio | Playback copy, or the original until that exists |
| POST | /api/v1/recordings/{recording_id}/transcribe | Queue again, for example after changing the model |

`GET /api/v1/raw-inputs` items carry `recording: { id, status, error, durationMs }`.

## Impact Callouts

### ⚠ Corrections are never overwritten
`recordings.transcript` is what the transcriber wrote. `raw_inputs.raw_content` is replaced only when it is empty or equal to the previous transcript.

### ⚠ whisper.cpp answers 200 for errors
`whisperclient` checks for the `text` field instead of the status alone.

### ⚠ Upload size and time
Both Go servers allow 10 minutes for a request (`PLANNER_WEB_READTIMEOUT`, `PLANNER_WEB_WRITETIMEOUT`) with 5 seconds for the headers. nginx refuses bodies over 1 MB unless `client_max_body_size` is raised, see `zarf/deploy/VPS-SETUP.md`.

## Env Vars

| Variable | Default | Notes |
|----------|---------|-------|
| `PLANNER_AUTH_UPLOAD_KEY` | empty | A second key that can only upload recordings, for a phone Shortcut or a recorder. `PLANNER_UPLOAD_KEY` in the secrets file |
| `PLANNER_RECORDINGS_DIR` | `recordings` | `/data/recordings` volume in Docker |
| `PLANNER_WHISPER_URL` | empty | Empty: recordings are kept and playable, without text |
| `PLANNER_WHISPER_LANGUAGE` | `en` | or `auto` |
| `PLANNER_WHISPER_TIMEOUT` | `30m` | per recording; Docker Compose sets `2h` |
| `PLANNER_WHISPER_MODEL` | `base-q5_1` | Docker Compose only |
