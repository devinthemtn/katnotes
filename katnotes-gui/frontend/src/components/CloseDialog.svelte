<script lang="ts">
  import Modal from './Modal.svelte';
  let { title, conflict, onquit, onclose }: { title: string; conflict: boolean; onquit: () => void; onclose: () => void } = $props();
</script>

<Modal {onclose} label="Unsaved changes">
  <h2>Close without saving “{title}”?</h2>
  <p class="hint" style="word-break: normal">
    {conflict
      ? 'The note also changed on disk. Go back to choose which version to keep, or your changes here are lost.'
      : 'Your latest changes could not be saved. If you close now, they are lost.'}
  </p>
  <div class="modal-actions">
    <button onclick={onclose}>Go back</button>
    <button class="danger" onclick={onquit}>Close and lose changes</button>
  </div>
</Modal>
