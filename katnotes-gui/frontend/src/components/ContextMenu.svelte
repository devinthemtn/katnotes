<script module lang="ts">
  export type ContextItem = { label: string; run: () => void; danger?: boolean; separator?: boolean }; // separator: a line above it
</script>

<script lang="ts">
  import { onMount } from 'svelte';
  // A right-click menu at x,y (window coordinates), kept inside the window.
  let { x, y, label, items, onclose }: { x: number; y: number; label: string; items: ContextItem[]; onclose: () => void } = $props();

  let el: HTMLUListElement;
  let left = $state(0);
  let top = $state(0);

  onMount(() => {
    const before = document.activeElement as HTMLElement | null;
    left = Math.max(4, Math.min(x, window.innerWidth - el.offsetWidth - 4));
    top = Math.max(4, Math.min(y, window.innerHeight - el.offsetHeight - 4));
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

  function onkeydown(e: KeyboardEvent) {
    const buttons = [...el.querySelectorAll('button')];
    const i = buttons.indexOf(document.activeElement as HTMLButtonElement);
    const last = buttons.length - 1;
    let to: number;
    if (e.key === 'ArrowDown') to = i >= last ? 0 : i + 1;
    else if (e.key === 'ArrowUp') to = i <= 0 ? last : i - 1;
    else if (e.key === 'Home') to = 0;
    else if (e.key === 'End') to = last;
    else if (e.key === 'Tab') { e.preventDefault(); onclose(); return; }
    else return; // Enter and Space click the button; the app handles Escape
    e.preventDefault();
    buttons[to]?.focus();
  }

  function pick(it: ContextItem) {
    onclose();
    it.run();
  }
</script>

<ul class="context-menu" role="menu" aria-label={label} tabindex="-1" bind:this={el}
  style:left="{left}px" style:top="{top}px" {onkeydown} oncontextmenu={(e) => e.preventDefault()}>
  {#each items as it (it.label)}
    <li role="none" class:separator={it.separator}>
      <button role="menuitem" class:danger={it.danger} tabindex="-1" onclick={() => pick(it)}
        onmouseenter={(e) => e.currentTarget.focus({ preventScroll: true })}>{it.label}</button>
    </li>
  {/each}
</ul>
