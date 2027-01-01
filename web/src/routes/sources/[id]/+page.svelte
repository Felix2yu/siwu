<script lang="ts">
  import { page } from '$app/state'
  import SourceEditor from '../../../components/SourceEditor.svelte'

  // 参数变化时强制重建（SvelteKit 对「同路由换参数」复用组件实例，
  // 与原 React 用 key 强制重建表单状态是同一个诉求）
  const id = $derived(Number(page.params.id))
</script>

{#key id}
  <SourceEditor {id} editing={true} />
{/key}
