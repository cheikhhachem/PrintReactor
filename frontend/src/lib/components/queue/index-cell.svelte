<script lang="ts">
    interface Props {
        index: number;
    }
    let { index }: Props = $props();
</script>

<div class="w-full text-center text-muted-foreground font-mono text-xs">
    {index + 1}
</div>
