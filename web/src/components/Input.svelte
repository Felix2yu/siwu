<script lang="ts">
  import { cn } from './ui'

  // 文本输入框：value 单向 + oninput/onchange 回传字符串（React 的 onChange 对文本框
  // 等价于 input 事件，对 select 才是 change；Select 组件用 onchange）。
  let {
    value = '',
    oninput,
    onchange,
    class: className = '',
    type = 'text',
    ...rest
  }: {
    value?: string | number
    oninput?: (value: string) => void
    onchange?: (value: string) => void
    class?: string
    type?: string
    placeholder?: string
    min?: number | string
    step?: number | string
    title?: string
    disabled?: boolean
    autofocus?: boolean
    'aria-label'?: string
  } = $props()
</script>

<input
  {type}
  value={value ?? ''}
  class={cn(
    'h-8 w-full rounded border border-line bg-panel px-2 text-[13px] outline-none',
    'placeholder:text-faint focus:border-accent/70 focus:ring-1 focus:ring-accent/25',
    className,
  )}
  oninput={(e) => oninput?.(e.currentTarget.value)}
  onchange={(e) => onchange?.(e.currentTarget.value)}
  {...rest}
/>
