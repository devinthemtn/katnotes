// The pure parts of the month view (components/MonthView.svelte). Months are
// "YYYY-MM", as NotesService.Month takes and returns them.

export const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

/** The month n months after m (before, when negative). */
export function shiftMonth(m: string, n: number): string {
  const [y, mo] = m.split('-').map(Number);
  const i = y * 12 + (mo - 1) + n;
  return `${String(Math.floor(i / 12)).padStart(4, '0')}-${String((i % 12) + 1).padStart(2, '0')}`;
}

/** "December 2026" for "2026-12". */
export function monthLabel(m: string): string {
  const [y, mo] = m.split('-').map(Number);
  return new Date(y, mo - 1, 1).toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
}

/** Days as rows of 7, with null before the 1st (weekday first) and after the last day. */
export function weeks<T>(first: number, days: T[]): (T | null)[][] {
  const cells: (T | null)[] = [...Array<null>(first).fill(null), ...days];
  while (cells.length % 7) cells.push(null);
  const out: (T | null)[][] = [];
  for (let i = 0; i < cells.length; i += 7) out.push(cells.slice(i, i + 7));
  return out;
}

/** The date n days after the YYYY-MM-DD date d. */
export function shiftDay(d: string, n: number): string {
  const [y, m, day] = d.split('-').map(Number);
  return new Date(Date.UTC(y, m - 1, day + n)).toISOString().slice(0, 10);
}

/** The same day of month m as date d, or m's last day when it's shorter. */
export function dayIn(m: string, d: string): string {
  const [y, mo] = m.split('-').map(Number);
  const last = new Date(Date.UTC(y, mo, 0)).getUTCDate();
  return `${m}-${String(Math.min(Number(d.slice(8)), last)).padStart(2, '0')}`;
}
