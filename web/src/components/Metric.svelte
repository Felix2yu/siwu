<script lang="ts">
  // 统计块固定三行（标题 / 数值 / 备注），备注为空时也占位，
  // 否则带备注和不带备注的块上下错位，数字会「高高低低」。
  let { label, value, hint }: { label: string; value: number; hint?: string } = $props()
</script>

<div class="min-w-[92px]">
  <p class="text-[11px] leading-4 text-faint">{label}</p>
  <p class="mt-0.5 font-mono text-[17px] leading-none tabular-nums">{value}</p>
  <p class="mt-1 text-[10px] leading-3 text-faint">{hint ?? '\u00A0'}</p>
</div>
