// A date without a time is due at the end of that local day.
// Returns undefined when no date was picked.
export function dueDateToIso(date: string): string | undefined {
  return date ? new Date(`${date}T23:59`).toISOString() : undefined
}
