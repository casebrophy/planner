import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { useRecorder } from '@/composables/useRecorder'

class FakeRecorder {
  static isTypeSupported = (type: string) => type === 'audio/mp4'
  static last: FakeRecorder
  state = 'inactive'
  mimeType = 'audio/mp4'
  ondataavailable: ((e: { data: Blob }) => void) | null = null
  onstop: (() => void) | null = null
  constructor() {
    FakeRecorder.last = this
  }
  start() {
    this.state = 'recording'
  }
  stop() {
    this.state = 'inactive'
    this.ondataavailable?.({ data: new Blob(['audio']) })
    this.onstop?.()
  }
}

const stopTrack = vi.fn()
const getUserMedia = vi.fn()

function setup() {
  const onRecorded = vi.fn()
  let result!: ReturnType<typeof useRecorder>
  const wrapper = mount(
    defineComponent({
      setup() {
        result = useRecorder(onRecorded)
        return {}
      },
      template: '<div />',
    }),
  )
  return { result, wrapper, onRecorded }
}

describe('useRecorder', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.stubGlobal('MediaRecorder', FakeRecorder)
    vi.stubGlobal('navigator', { mediaDevices: { getUserMedia } })
    getUserMedia.mockResolvedValue({ getTracks: () => [{ stop: stopTrack }] })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('hands over the audio and releases the microphone on stop', async () => {
    const { result, wrapper, onRecorded } = setup()
    await result.start()
    expect(result.recording.value).toBe(true)

    result.stop()
    expect(result.recording.value).toBe(false)
    expect(onRecorded).toHaveBeenCalledTimes(1)
    expect(onRecorded.mock.calls[0]![0].type).toBe('audio/mp4')
    expect(stopTrack).toHaveBeenCalled()
    wrapper.unmount()
  })

  it('keeps the audio when the system ends the recording or the screen changes', async () => {
    const first = setup()
    await first.result.start()
    FakeRecorder.last.stop()
    expect(first.onRecorded).toHaveBeenCalledTimes(1)
    first.wrapper.unmount()

    const second = setup()
    await second.result.start()
    second.wrapper.unmount()
    expect(second.onRecorded).toHaveBeenCalledTimes(1)
  })

  it('drops the audio on cancel', async () => {
    const { result, wrapper, onRecorded } = setup()
    await result.start()
    result.cancel()
    expect(onRecorded).not.toHaveBeenCalled()
    expect(stopTrack).toHaveBeenCalled()
    wrapper.unmount()
  })

  it('explains a blocked microphone', async () => {
    getUserMedia.mockRejectedValue(Object.assign(new Error('denied'), { name: 'NotAllowedError' }))
    const { result, wrapper } = setup()
    await result.start()
    expect(result.error.value).toContain('blocked')
    expect(result.recording.value).toBe(false)
    wrapper.unmount()
  })

  it('explains when the page cannot record at all', async () => {
    vi.stubGlobal('navigator', {})
    const { result, wrapper } = setup()
    await result.start()
    expect(result.error.value).toContain('cannot record')
    wrapper.unmount()
  })
})
