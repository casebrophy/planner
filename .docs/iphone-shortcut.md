# Record from an iPhone Shortcut

A Shortcut can record your voice, or take a Voice Memo you share, and send it straight to the Inbox. It doesn't need the browser. It works from the Home Screen, the Action button, Back Tap or the Lock Screen.

## 1. Make an upload key (once, on your computer)

The key can only upload recordings. It can't read or change anything, so losing the phone doesn't expose the planner.

```bash
make secrets-add KEY=PLANNER_UPLOAD_KEY VALUE=$(openssl rand -hex 32)
make secrets-show   # shows the key, copy it to the phone
```

Commit and push `.secrets.env`, and the next deploy picks it up. nginx must allow large uploads, see `client_max_body_size` in `zarf/deploy/VPS-SETUP.md`.

## 2. Build the Shortcut (on the phone)

Open Shortcuts, tap **+**, name it "Planner", and add these actions in order. The names are Apple's and can differ slightly between iOS versions.

1. **Record Audio.** Open its options. Set Audio Quality to Normal, Start Recording to Immediately and Finish Recording to On Tap.
2. **Save File.** Turn off Ask Where to Save and pick a folder, for example Shortcuts/Planner. This keeps a copy on the phone if the upload fails.
3. **Get Contents of URL.** The URL is `https://api.yourdomain.com/api/v1/recordings`, with your own domain. Open its options:
   - Method: POST
   - Headers: add `X-API-Key` with the upload key as its value
   - Request Body: File, and choose the **Recorded Audio** variable
4. **Get Dictionary Value.** Get the Value for `rawInputId` in Contents of URL.
5. **If** Dictionary Value **has any value**: **Show Notification** "Saved to planner". **Otherwise**: **Show Notification** "Not uploaded, the recording is in Files".

Run it once and allow the microphone and the connection when iOS asks. The recording shows up in the Inbox, and its text follows after a moment.

If the phone is offline, step 3 stops the Shortcut with an error. The recording is still in the folder from step 2. Use Upload audio in the Inbox to send it later.

## 3. Put it within reach

- **Action button:** Settings, Action Button, Shortcut, Planner.
- **Back Tap:** Settings, Accessibility, Touch, Back Tap.
- **Home Screen:** the Shortcut's details, Add to Home Screen.

Starting it by voice through Siri may not work, because Siri also uses the microphone.

## Sharing a Voice Memo

Make a second Shortcut and turn on **Show in Share Sheet** in its details, accepting Media and Files. It needs only steps 3 to 5, with **Shortcut Input** as the file in step 3. It then appears when you tap Share on a Voice Memo.

## Checking the key without a phone

```bash
curl -X POST "https://api.yourdomain.com/api/v1/recordings" \
  -H "X-API-Key: $UPLOAD_KEY" -H "Content-Type: audio/mp4" \
  --data-binary @memo.m4a
```

An answer with a `rawInputId` means it worked. A 401 means the key is wrong or not deployed yet. A 413 comes from nginx.
