<script lang="ts">
  let {
    label,
    checked = false,
    onchange,
    ...rest
  }: {
    label: string
    checked?: boolean
    onchange?: (next: boolean) => void
    disabled?: boolean
    title?: string
    'aria-label'?: string
  } = $props()
</script>

<label class="inline-flex cursor-pointer items-center gap-2 text-[12px] text-muted">
  <input
    type="checkbox"
    class="size-3.5 accent-[var(--c-accent)]"
    {checked}
    onchange={(e) => onchange?.(e.currentTarget.checked)}
    {...rest}
  />
  {label}
</label>
