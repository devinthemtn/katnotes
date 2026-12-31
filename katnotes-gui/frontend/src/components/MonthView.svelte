<script lang="ts">
  // The journal as a month calendar: each day's entry, and the tasks due on
  // it. Data from NotesService.Month (internal/notes/month.go); the date
  // arithmetic in ../month.ts. The TUI's version is internal/tui/month.go.
  import { tick } from 'svelte';
  import { NotesService as api } from '../../bindings/github.com/devinthemtn/katnotes/katnotes-gui';
  import type { Month, MonthDay } from '../../bindings/github.com/devinthemtn/katnotes/internal/notes';
  import { WEEKDAYS, shiftMonth, monthLabel, weeks, shiftDay, dayIn } from '../month';

  let {
    month = $bindable(),
    current,
    version,
    onopen,
    ontask,
    ontag,
    onclose,
  }: {
    month: string; // YYYY-MM, or '' for this month
    current: string | null; // "kind/id" of the open note
    version: number; // changes when notes did: read the month again
    onopen: (date: string, exists: boolean) => void;
    ontask: (kind: string, id: string, line: number) => void;
    ontag: (tag: string) => void;
    onclose: () => void;
  } = $props();

  const MAX_DUE = 3;

  let data = $state<Month | null>(null);
  let err = $state('');
  let sel = $state(''); // the day arrow keys start from
  let grid: HTMLDivElement | undefined = $state();
  let focusSel = false; // focus the selected day once its month is drawn
  let seq = 0;

  const rows = $derived(data ? weeks(data.first, data.days ?? []) : []);
  const written = $derived((data?.days ?? []).filter((d) => d.note).length);

  $effect(() => {
    void version;
    load(month);
  });

  async function load(m: string) {
    const n = ++seq;
    try {
      const got = await api.Month(m);
      if (n !== seq || !got) return;
      data = got;
      err = '';
      if (!sel.startsWith(got.month)) {
        sel = got.today.startsWith(got.month) ? got.today : `${got.month}-01`;
      }
      if (focusSel) {
        focusSel = false;
        await tick();
        focusDay();
      }
    } catch (e) {
      if (n === seq) err = e instanceof Error ? e.message : String(e);
    }
  }

  function focusDay() {
    grid?.querySelector<HTMLElement>(`[data-date="${sel}"]`)?.focus();
  }

  function go(n: number) {
    if (data) month = shiftMonth(month || data.month, n);
  }

  async function select(date: string) {
    sel = date;
    if (data && !date.startsWith(data.month)) {
      focusSel = true;
      month = date.slice(0, 7);
      return;
    }
    await tick();
    focusDay();
  }

  const STEPS: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 };

  function onDayKey(e: KeyboardEvent, d: MonthDay) {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key in STEPS) {
      e.preventDefault();
      select(shiftDay(d.date, STEPS[e.key]));
    } else if (e.key === 'PageUp' || e.key === 'PageDown') {
      e.preventDefault();
      select(dayIn(shiftMonth(d.date.slice(0, 7), e.key === 'PageUp' ? -1 : 1), d.date));
    }
  }

  function dayLabel(d: MonthDay): string {
    const open = (d.due ?? []).filter((r) => !r.task.done).length;
    return `${d.date}: ${d.note ? 'open the entry' : 'create an entry'}${open ? `, ${open} due` : ''}`;
  }
</script>

<section class="month-view">
  <header class="tasks-head">
    <h2>{data ? monthLabel(data.month) : 'Month'} <span class="tasks-total">{written} {written === 1 ? 'entry' : 'entries'}</span></h2>
    <div class="seg">
      <button onclick={() => go(-1)} title="Previous month (PgUp)" aria-label="Previous month">‹</button>
      <button onclick={() => (month = '')}>Today</button>
      <button onclick={() => go(1)} title="Next month (PgDn)" aria-label="Next month">›</button>
    </div>
    <span class="spacer"></span>
    <button class="link" onclick={onclose} title="Esc">Back to note</button>
  </header>
  {#if err}<p class="error">{err}</p>{/if}
  <div class="weekdays" aria-hidden="true">
    {#each WEEKDAYS as w (w)}<span>{w}</span>{/each}
  </div>
  <div class="grid" bind:this={grid} style:grid-template-rows="repeat({rows.length}, minmax(64px, 1fr))">
    {#each rows.flat() as d, i (d?.date ?? `blank${i}`)}
      {#if d}
        {@const due = d.due ?? []}
        <div
          class="day"
          class:written={d.note && !d.empty}
          class:template={d.note && d.empty}
          class:today={d.date === data?.today}
          class:current={current === `journal/${d.date}`}
        >
          <!-- Covers the cell, under the tags and tasks, which are buttons too. -->
          <button
            class="open"
            data-date={d.date}
            tabindex={d.date === sel ? 0 : -1}
            aria-label={dayLabel(d)}
            onfocus={() => (sel = d.date)}
            onclick={() => onopen(d.date, !!d.note)}
            onkeydown={(e) => onDayKey(e, d)}
          ></button>
          <div class="top">
            <span class="num">{Number(d.date.slice(8))}</span>
            {#if d.note?.tags?.length}
              <span class="tags">
                {#each d.note.tags as t (t)}<button class="tag" onclick={() => ontag(t)} title="Filter by #{t}">#{t}</button>{/each}
              </span>
            {/if}
          </div>
          {#if due.length}
            <ul class="due">
              {#each due.slice(0, MAX_DUE) as r (`${r.note.kind}/${r.note.id}#${r.task.line}`)}
                <li>
                  <button
                    class:done={r.task.done}
                    class:overdue={!r.task.done && d.date < (data?.today ?? '')}
                    onclick={() => ontask(r.note.kind, r.note.id, r.task.line)}
                    title="Due: {r.task.text} ({r.note.title})"
                  >{r.task.done ? '☑' : '☐'} {r.task.text || '(empty task)'}</button>
                </li>
              {/each}
              {#if due.length > MAX_DUE}
                <li class="more" title={due.slice(MAX_DUE).map((r) => r.task.text).join('\n')}>+{due.length - MAX_DUE} more</li>
              {/if}
            </ul>
          {/if}
          {#if d.excerpt?.length}
            <div class="excerpt">{#each d.excerpt as line, j (j)}<div>{line}</div>{/each}</div>
          {/if}
        </div>
      {:else}
        <div class="blank"></div>
      {/if}
    {/each}
  </div>
</section>

<style>
  .month-view { flex: 1; display: flex; flex-direction: column; min-height: 0; min-width: 0; container-type: inline-size; }
  .spacer { flex: 1; }
  .error { color: var(--danger); margin: 8px 20px; }
  .weekdays, .grid { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 4px; padding: 0 16px; }
  .weekdays { padding-top: 10px; font-size: 12px; color: var(--muted); }
  .weekdays span { padding: 0 6px; }
  .grid { flex: 1; min-height: 0; overflow-y: auto; padding-top: 4px; padding-bottom: 16px; }
  .day {
    position: relative; display: flex; flex-direction: column; gap: 3px; min-width: 0; overflow: hidden;
    padding: 4px 6px; border: 1px solid var(--border); border-radius: 6px; font-size: 12px; line-height: 1.4;
  }
  .day.written { background: var(--accent-soft); }
  .day.template { border-style: dashed; }
  .day:hover { border-color: var(--accent); }
  .day.current { border-color: var(--accent); }
  .open { position: absolute; inset: 0; padding: 0; border: 0; border-radius: 5px; background: none; }
  .open:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
  /* Text lets clicks through to .open; the tags and tasks take their own. */
  .top, .due, .excerpt { position: relative; pointer-events: none; }
  .top button, .due button, .more { pointer-events: auto; }
  .top { display: flex; align-items: center; gap: 6px; flex: none; }
  .num { color: var(--muted); min-width: 20px; text-align: center; border-radius: 10px; }
  .written .num { color: var(--text); font-weight: 600; }
  .today .num { background: var(--accent); color: var(--accent-text); }
  .tags { display: flex; gap: 4px; min-width: 0; overflow: hidden; }
  .tag { flex: none; padding: 0 5px; border: 0; border-radius: 8px; font-size: 11px; background: var(--accent-soft); color: var(--accent); }
  .written .tag { background: var(--panel); }
  .due { list-style: none; margin: 0; padding: 0; flex: none; }
  .due button {
    display: block; width: 100%; padding: 0; border: 0; background: none; text-align: left;
    white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
  }
  .due button:hover { color: var(--accent); }
  .due .overdue { color: var(--danger); }
  .due .done { color: var(--muted); text-decoration: line-through; }
  .more { color: var(--muted); }
  .excerpt { color: var(--muted); min-height: 0; overflow: hidden; }
  .excerpt div { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  @container (max-width: 560px) {
    .weekdays, .grid { gap: 2px; padding-left: 8px; padding-right: 8px; }
    .tags, .excerpt { display: none; }
  }
</style>
