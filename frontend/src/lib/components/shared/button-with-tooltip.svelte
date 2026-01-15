<script lang="ts">
	import { Button, type ButtonProps } from '$lib/components/ui/button';
	import {
		Tooltip,
		TooltipContent,
		TooltipTrigger
	} from '$lib/components/ui/tooltip';
	import type { Snippet } from 'svelte';

	interface Props extends ButtonProps {
		tooltip?: string;
		tooltipSide?: 'top' | 'right' | 'bottom' | 'left';
		children?: Snippet;
	}

	let { 
		tooltip,
		tooltipSide = 'bottom',
		children: content,
		...buttonProps
	}: Props = $props();
</script>

{#if tooltip}
	<Tooltip>
		<TooltipTrigger>
			<Button {...buttonProps}>
				{#if content}
					{@render content()}
				{/if}
			</Button>
		</TooltipTrigger>
		<TooltipContent side={tooltipSide} class="px-2 py-1 text-xs">
			{tooltip}
		</TooltipContent>
	</Tooltip>
{:else}
	<Button {...buttonProps}>
		{#if content}
			{@render content()}
		{/if}
	</Button>
{/if}
