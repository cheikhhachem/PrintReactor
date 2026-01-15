<script lang="ts">
  interface Props {
    type: string;
  }
  let { type }: Props = $props();
</script>

<span class="uppercase font-mono text-xs text-muted-foreground bg-muted px-1 rounded">
  {type}
</span>
