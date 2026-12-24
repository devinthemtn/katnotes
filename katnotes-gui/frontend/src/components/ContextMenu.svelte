<script module lang="ts">
  export type ContextItem = {
    label: string;
    key?: string; // when labels may repeat
    run?: () => void;
    children?: ContextItem[]; // a submenu, in place of run (one level)
    danger?: boolean;
    separator?: boolean; // a line above it
  };
</script>

<script lang="ts">
  import { onMount, tick } from 'svelte';
  // A right-click menu at x,y (window coordinates), kept inside the window.
  let { x, y, label, items, onclose }: { x: number; y: number; label: string; items: ContextItem[]; onclose: () => void } = $props();

  let el: HTMLUListElement;
  let left = $state(0);
  let top = $state(0);
  // The open submenu: its item's index and place.
  let sub = $state(-1);
  let subEl: HTMLUListElement | undefined = $state();
  let subLeft = $state(0);
  let subTop = $state(0);

  // Where to put ul so it shows at x,y but inside the window. The app's text
  // size is a CSS zoom, which scales left and top but not mouse positions.
  function place(ul: HTMLElement, x: number, y: number): [number, number] {
    const zoom = ul.getBoundingClientRect().width / ul.offsetWidth || 1;
    ul.style.maxHeight = `${(window.innerHeight - 8) / zoom}px`;
    const { width, height } = ul.getBoundingClientRect();
    return [
      Math.max(4, Math.min(x, window.innerWidth - width - 4)) / zoom,
      Math.max(4, Math.min(y, window.innerHeight - height - 4)) / zoom,
    ];
  }

  onMount(() => {
    const before = document.activeElement as HTMLElement | null;
    [left, top] = place(el, x, y);
    el.focus({ preventScroll: true });
    const outside = (e: Event) => { if (!el.contains(e.target as Node)) onclose(); };
    window.addEventListener('pointerdown', outside, true);
    window.addEventListener('scroll', outside, true);
    window.addEventListener('resize', onclose);
    window.addEventListener('blur', onclose);
    return () => {
      window.removeEventListener('pointerdown', outside, true);
      window.removeEventListener('scroll', outside, true);
      window.removeEventListener('resize', onclose);
      window.removeEventListener('blur', onclose);
      // Give the focus back unless something else has taken it.
      const now = document.activeElement;
      if (!now || now === document.body || el?.contains(now)) before?.focus({ preventScroll: true });
    };
  });

  const buttonsOf = (ul: HTMLElement) => [...ul.querySelectorAll<HTMLButtonElement>(':scope > li > button')];

  // Open item i's submenu beside it, on the left when the right has no room.
  async function openSub(i: number, focus: boolean) {
    if (sub !== i) {
      sub = i;
      await tick();
      if (!subEl || sub !== i) return;
      const b = buttonsOf(el)[i].getBoundingClientRect();
      const w = subEl.getBoundingClientRect().width;
      [subLeft, subTop] = place(subEl, b.right + w + 4 <= window.innerWidth ? b.right : b.left - w, b.top - 5);
      await tick();
    }
    if (focus && subEl) buttonsOf(subEl)[0]?.focus({ preventScroll: true });
  }

  function onkeydown(e: KeyboardEvent) {
    const inSub = !!subEl && subEl.contains(document.activeElement);
    const buttons = buttonsOf(inSub ? subEl! : el);
    const i = buttons.indexOf(document.activeElement as HTMLButtonElement);
    const last = buttons.length - 1;
    let to: number;
    if (e.key === 'ArrowDown') to = i >= last ? 0 : i + 1;
    else if (e.key === 'ArrowUp') to = i <= 0 ? last : i - 1;
    else if (e.key === 'Home') to = 0;
    else if (e.key === 'End') to = last;
    else if (e.key === 'ArrowRight' && !inSub && items[i]?.children) { e.preventDefault(); openSub(i, true); return; }
    else if (e.key === 'ArrowLeft' && inSub) {
      e.preventDefault();
      const back = sub;
      buttonsOf(el)[back]?.focus();
      sub = -1;
      return;
    } else if (e.key === 'Tab') { e.preventDefault(); onclose(); return; }
    else return; // Enter and Space click the button; the app handles Escape
    e.preventDefault();
    if (!inSub) sub = -1;
    buttons[to]?.focus();
  }

  function pick(it: ContextItem, i = -1) {
    if (it.children) { openSub(i, true); return; }
    onclose();
    it.run?.();
  }
</script>

<ul class="context-menu" role="menu" aria-label={label} tabindex="-1" bind:this={el}
  style:left="{left}px" style:top="{top}px" {onkeydown} oncontextmenu={(e) => e.preventDefault()}>
  {#each items as it, i (it.key ?? it.label)}
    <li role="none" class:separator={it.separator}>
      <button role="menuitem" class:danger={it.danger} class:open={sub === i} tabindex="-1" onclick={() => pick(it, i)}
        aria-haspopup={it.children ? 'menu' : undefined} aria-expanded={it.children ? sub === i : undefined}
        onmouseenter={(e) => { e.currentTarget.focus({ preventScroll: true }); if (it.children) openSub(i, false); else sub = -1; }}
      >{it.label}{#if it.children}<span class="arrow" aria-hidden="true">▸</span>{/if}</button>
      {#if it.children && sub === i}
        <ul class="context-menu" role="menu" aria-label={it.label} bind:this={subEl} style:left="{subLeft}px" style:top="{subTop}px">
          {#each it.children as c (c.key ?? c.label)}
            <li role="none" class:separator={c.separator}>
              <button role="menuitem" class:danger={c.danger} tabindex="-1" onclick={() => pick(c)}
                onmouseenter={(e) => e.currentTarget.focus({ preventScroll: true })}>{c.label}</button>
            </li>
          {/each}
        </ul>
      {/if}
    </li>
  {/each}
</ul>
