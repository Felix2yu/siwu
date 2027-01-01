<script lang="ts">
  import { answerConfirm, getPending } from '../lib/confirm.svelte'
  import Button from './Button.svelte'
  import Modal from './Modal.svelte'

  // 全站唯一的确认对话框宿主：挂在 +layout.svelte 里，
  // 任意组件 `if (await confirm({...})) mutate()` 后由它渲染。
  // 一次只显示一个：后开的确认会把前一个按「取消」结算，避免堆叠后分不清答的是哪个。
  let cancelBtn = $state<HTMLButtonElement | null>(null)
  let okBtn = $state<HTMLButtonElement | null>(null)

  const pending = $derived(getPending())
</script>

{#if pending}
  <Modal
    title={pending.title}
    onClose={() => answerConfirm(false)}
    initialFocus={() => (pending.danger ? cancelBtn : okBtn)}
  >
    {#if pending.description}
      <p class="text-[12px] leading-5 text-muted">{pending.description}</p>
    {/if}
    <div class="mt-4 flex justify-end gap-2">
      <Button bind:ref={cancelBtn} variant="default" onclick={() => answerConfirm(false)}>
        {pending.cancelLabel ?? '取消'}
      </Button>
      <Button
        bind:ref={okBtn}
        variant={pending.danger ? 'danger' : 'primary'}
        onclick={() => answerConfirm(true)}
      >
        {pending.confirmLabel ?? '确认'}
      </Button>
    </div>
  </Modal>
{/if}
