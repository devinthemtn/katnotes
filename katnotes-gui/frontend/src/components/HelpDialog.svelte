<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from './Modal.svelte';
  import appIcon from '../../../build/appicon.svg';
  import type { Spec as CmdSpec } from '../../bindings/github.com/devinthemtn/katnotes/internal/commands';
  import { NotesService as api } from '../../bindings/github.com/devinthemtn/katnotes/katnotes-gui';
  import type { UpdateInfo } from '../../bindings/github.com/devinthemtn/katnotes/katnotes-gui/models';
  import { Browser } from '@wailsio/runtime';
  let {
    sections,
    catalog,
    cmdKeys,
    version,
    beforeinstall,
    onclose,
  }: {
    sections: { title: string; keys: [string, string][] }[];
    catalog: CmdSpec[];
    cmdKeys: Record<string, string>;
    version: string;
    // Saves the open note, as updating closes the app; false: it couldn't.
    beforeinstall: () => Promise<boolean>;
    onclose: () => void;
  } = $props();

  // Update bar: checked when help opens (the Go side caches the answer).
  let upd = $state<UpdateInfo | null>(null);
  let updState = $state<'checking' | 'idle' | 'installing' | 'done' | 'error'>('checking');
  let updErr = $state('');

  function errMsg(e: unknown): string {
    if (e && typeof e === 'object' && 'message' in e) return String((e as any).message);
    return String(e);
  }
  async function check(fresh = false) {
    updState = 'checking';
    try {
      upd = await api.CheckUpdate(fresh);
      updState = 'idle';
    } catch (e) {
      updErr = errMsg(e);
      updState = 'error';
    }
  }
  async function install() {
    if (!(await beforeinstall())) { onclose(); return; }
    updState = 'installing';
    try {
      await api.InstallUpdate();
      updState = 'done';
    } catch (e) {
      updErr = errMsg(e);
      updState = 'error';
    }
  }
  function openRelease() {
    if (upd?.releaseUrl) Browser.OpenURL(upd.releaseUrl).catch(() => {});
  }
  const mobileURL = 'https://github.com/devinthemtn/katnotes-mobile';
  function openMobile() {
    Browser.OpenURL(mobileURL).catch(() => {});
  }
  onMount(() => { check(); });

  function usage(c: CmdSpec): string {
    return [c.name, ...(c.args ?? []).map((a) => {
      const n = a.name + (a.rest || a.many ? '…' : '');
      return a.optional ? `[${n}]` : `<${n}>`;
    })].join(' ');
  }
</script>

<Modal {onclose} cls="help" label="Keyboard help">
  <header class="help-head">
    <div class="help-brand">
      <img class="help-icon" src={appIcon} alt="" width="44" height="44" />
      <div>
        <div class="help-title">Keyboard help</div>
        <div class="help-sub">KatNotes desktop</div>
      </div>
    </div>
    <span class="version-pill">katnotes-gui {version || 'dev'}</span>
  </header>
  <div class="update-bar" class:has-update={upd?.newer && updState === 'idle'} aria-live="polite">
    {#if updState === 'checking'}
      <span class="hint">Checking for updates…</span>
    {:else if updState === 'installing'}
      <span>Downloading {upd?.latest}…</span>
    {:else if updState === 'done'}
      <span>{navigator.userAgent.includes('Windows') ? 'Installer started: KatNotes will close.' : `Updated to ${upd?.latest}: restarting…`}</span>
    {:else if updState === 'error'}
      <span class="update-err" title={updErr}>Update failed: {updErr}</span>
      <button onclick={() => check(true)}>Retry</button>
    {:else if upd?.newer}
      <span><strong>{upd.latest}</strong> is available (you have {upd.current}).</span>
      {#if upd.canInstall}
        <button class="primary" onclick={install}>Update now</button>
      {:else}
        <button class="primary" onclick={openRelease}>Download</button>
      {/if}
    {:else if upd && !/^v?\d+\.\d+\.\d+/.test(upd.current)}
      <span class="hint">Development build; the newest release is {upd.latest}.</span>
      <button onclick={openRelease}>Release page</button>
    {:else}
      <span class="hint">✓ Up to date{upd ? ` (${upd.latest})` : ''}</span>
      <button onclick={() => check(true)}>Check again</button>
    {/if}
  </div>
  <div class="help-body">
    {#each sections as sec (sec.title)}
      <h3>{sec.title}</h3>
      <dl>
        {#each sec.keys as [k, d], i (i)}
          <dt><kbd>{k}</kbd></dt>
          <dd>{d}</dd>
        {/each}
      </dl>
    {/each}
    <h3>KatNotes on your phone</h3>
    <p class="help-text">
      KatNotes mobile is the Android app for these notes. It syncs with the same GitHub repository as
      <kbd>:sync</kbd>, or with a OneDrive or Google Drive folder. Setup steps are on its GitHub page:
      <button class="link" onclick={openMobile}>github.com/devinthemtn/katnotes-mobile</button>
    </p>
    <h3>Command palette</h3>
    <dl>
      {#each catalog as c (c.name)}
        <dt><kbd>:{usage(c)}</kbd></dt>
        <dd>{c.desc}{#if cmdKeys[c.name]} <span class="hint">({cmdKeys[c.name]})</span>{/if}</dd>
      {/each}
    </dl>
  </div>
  <footer class="help-foot">
    <span class="hint">Esc or ? to close</span>
    <button class="primary" onclick={onclose}>Close</button>
  </footer>
</Modal>
