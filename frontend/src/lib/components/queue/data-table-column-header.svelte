<script lang="ts">
	import type { Column } from "@tanstack/table-core";
	import ArrowUp from '@lucide/svelte/icons/arrow-up';
	import ArrowDown from '@lucide/svelte/icons/arrow-down';
	import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
	import { cn } from "$lib/utils";
	import { Button } from "$lib/components/ui/button";

	type Props<TData, TValue> = {
		column: Column<TData, TValue>;
		title: string;
		class?: string;
	};

	let { column, title, class: className }: Props<any, any> = $props();
</script>

<div class={cn("flex items-center w-full h-full", className)}>
    <Button
        variant="ghost"
        class="w-full h-full justify-start px-2 font-semibold hover:bg-muted/50 rounded-none text-left"
        onclick={() => column.toggleSorting(column.getIsSorted() === "asc")}
    >
        {#if column.getIsSorted() === "desc"}
            <ArrowDown class="h-4 w-4" />
        {:else if column.getIsSorted() === "asc"}
            <ArrowUp class="h-4 w-4" />
        {:else}
            <ChevronsUpDown class="h-4 w-4 opacity-0 group-hover:opacity-50" />
        {/if}
        <span>{title}</span>
    </Button>
</div>
