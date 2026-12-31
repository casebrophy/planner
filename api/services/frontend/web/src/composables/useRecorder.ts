import { ref, onUnmounted } from 'vue'

const MIME_TYPES = ['audio/webm;codecs=opus', 'audio/mp4', 'audio/ogg;codecs=opus']
// Plenty for speech, and keeps a ten minute recording under 3 MB.
const BITS_PER_SECOND = 32_000

function describe(e: unknown): string {
  const name = e instanceof Error ? e.name : ''
  if (name === 'NotAllowedError') return 'Microphone access is blocked for this site'
  if (name === 'NotFoundError') return 'No microphone found'
  return 'Recording could not start'
}

// Records from the microphone. onRecorded gets the audio however the recording ends,
// including when the system stops it, unless it was cancelled.
export function useRecorder(onRecorded: (audio: Blob) => void) {
  const recording = ref(false)
  const starting = ref(false)
  const seconds = ref(0)
  const error = ref<string | null>(null)

  let recorder: MediaRecorder | null = null
  let timer: ReturnType<typeof setInterval> | undefined
  let wakeLock: WakeLockSentinel | null = null
  let cancelled = false
  let unmounted = false

  // Leaving the page would lose the recording, so have the browser ask first.
  function warnBeforeLeaving(e: BeforeUnloadEvent) {
    e.preventDefault()
  }

  async function start() {
    if (recording.value || starting.value) return
    error.value = null
    // Browsers only offer the microphone on https and localhost.
    if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
      error.value = 'This browser cannot record here. Uploading an audio file still works.'
      return
    }

    starting.value = true
    let stream: MediaStream | undefined
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      if (unmounted) {
        stream.getTracks().forEach((t) => t.stop())
        return
      }
      begin(stream)
    } catch (e) {
      stream?.getTracks().forEach((t) => t.stop())
      error.value = describe(e)
    } finally {
      starting.value = false
    }
  }

  function begin(stream: MediaStream) {
    const mimeType = MIME_TYPES.find((t) => MediaRecorder.isTypeSupported(t))
    const chunks: Blob[] = []
    const current = new MediaRecorder(stream, { mimeType, audioBitsPerSecond: BITS_PER_SECOND })

    current.ondataavailable = (e) => {
      if (e.data.size > 0) chunks.push(e.data)
    }
    current.onstop = () => {
      stream.getTracks().forEach((t) => t.stop())
      clearInterval(timer)
      window.removeEventListener('beforeunload', warnBeforeLeaving)
      wakeLock?.release().catch(() => {})
      wakeLock = null
      recording.value = false
      if (!cancelled && chunks.length > 0) {
        onRecorded(new Blob(chunks, { type: current.mimeType || mimeType }))
      }
    }

    cancelled = false
    current.start(1000)
    recorder = current
    recording.value = true

    const startedAt = Date.now()
    seconds.value = 0
    timer = setInterval(() => {
      seconds.value = Math.floor((Date.now() - startedAt) / 1000)
    }, 250)
    window.addEventListener('beforeunload', warnBeforeLeaving)

    // A phone that locks its screen stops the microphone.
    navigator.wakeLock
      ?.request('screen')
      .then((lock) => {
        if (recording.value) wakeLock = lock
        else lock.release().catch(() => {})
      })
      .catch(() => {})
  }

  function stop() {
    if (recorder && recorder.state !== 'inactive') recorder.stop()
  }

  function cancel() {
    cancelled = true
    stop()
  }

  // Going to another screen ends the recording and keeps it.
  onUnmounted(() => {
    unmounted = true
    stop()
  })

  return { recording, starting, seconds, error, start, stop, cancel }
}
