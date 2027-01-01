<script lang="ts">
  // 品牌标记：守夜的弦月与一颗通知点；月牙随前景色，点用主题 accent
  let { size = 20 }: { size?: number } = $props()
</script>

<svg width={size} height={size} viewBox="0 0 512 512" aria-hidden="true">
  <path
    fill-rule="evenodd"
    d="M258 86a172 172 0 1 0 168 208 138 138 0 0 1-168-208Z"
    fill="currentColor"
  />
  <circle cx="402" cy="116" r="40" fill="var(--c-accent)" />
</svg>
