import { describe, it, expect } from 'vitest'
import { dueDateToIso } from '@/helpers/dueDate'

describe('dueDateToIso', () => {
  it('is undefined when no date was picked', () => {
    expect(dueDateToIso('')).toBeUndefined()
  })

  it('is the end of that local day', () => {
    expect(dueDateToIso('2027-01-05')).toBe(new Date('2027-01-05T23:59').toISOString())
  })
})
