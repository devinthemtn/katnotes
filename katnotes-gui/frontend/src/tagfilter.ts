// The Tags tab's filter box: a case-insensitive substring match, with a
// leading "#" ignored so "#wo" and "wo" both find #work.

export function tagNeedle(q: string): string {
  return q.trim().replace(/^#+/, '').toLowerCase();
}

// matchesTag reports whether any of the fields contains the query; an empty
// query matches everything.
export function matchesTag(q: string, ...fields: string[]): boolean {
  const n = tagNeedle(q);
  return !n || fields.some((f) => f.toLowerCase().includes(n));
}
