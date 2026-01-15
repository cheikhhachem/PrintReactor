<script lang="ts" context="module">
	import { createToaster } from '@melt-ui/svelte';

	export type ToastData = {
		title: string;
		description: string;
		type: 'success' | 'error' | 'warning' | 'info';
	};

	const {
		elements: { content, title, description, close },
		helpers,
		states: { toasts },
		actions: { portal }
	} = createToaster<ToastData>({
		closeDelay: 4000
	});

	export const addToast = helpers.addToast;
</script>

<script lang="ts">
	import { melt } from '@melt-ui/svelte';
	import { flip } from 'svelte/animate';
	import { fly } from 'svelte/transition';
	import XIcon from '@lucide/svelte/icons/x';
	import CheckCircleIcon from '@lucide/svelte/icons/check-circle';
	import AlertCircleIcon from '@lucide/svelte/icons/alert-circle';
	import InfoIcon from '@lucide/svelte/icons/info';
	import AlertTriangleIcon from '@lucide/svelte/icons/alert-triangle';
	import { cn } from '$lib/utils.js';

	function getToastStyles(type: ToastData['type']) {
		switch (type) {
			case 'success':
				return 'border-green-500/50 bg-green-50 dark:bg-green-950/20';
			case 'error':
				return 'border-red-500/50 bg-red-50 dark:bg-red-950/20';
			case 'warning':
				return 'border-yellow-500/50 bg-yellow-50 dark:bg-yellow-950/20';
			case 'info':
				return 'border-blue-500/50 bg-blue-50 dark:bg-blue-950/20';
		}
	}

	function getIconColor(type: ToastData['type']) {
		switch (type) {
			case 'success':
				return 'text-green-600 dark:text-green-400';
			case 'error':
				return 'text-red-600 dark:text-red-400';
			case 'warning':
				return 'text-yellow-600 dark:text-yellow-400';
			case 'info':
				return 'text-blue-600 dark:text-blue-400';
		}
	}

	function getIcon(type: ToastData['type']) {
		switch (type) {
			case 'success':
				return CheckCircleIcon;
			case 'error':
				return AlertCircleIcon;
			case 'warning':
				return AlertTriangleIcon;
			case 'info':
				return InfoIcon;
		}
	}
</script>

<div
	use:portal
	class="fixed top-0 right-0 z-[100] m-4 flex flex-col gap-2 pointer-events-none backdrop-blur-sm"
>
	{#each $toasts as { id, data } (id)}
		{@const Icon = getIcon(data.type)}
		<div
			use:melt={$content(id)}
			animate:flip={{ duration: 300 }}
			in:fly={{ duration: 200, x: 300 }}
			out:fly={{ duration: 200, x: 300 }}
			class={cn(
				'pointer-events-auto relative flex w-full max-w-sm items-start gap-3 rounded-lg border p-4 shadow-lg',
				getToastStyles(data.type)
			)}
		>
			<Icon class={cn('h-5 w-5 flex-shrink-0 mt-0.5', getIconColor(data.type))} />
			<div class="flex-1 space-y-1">
				<h3 use:melt={$title(id)} class="text-sm font-semibold">
					{data.title}
				</h3>
				<div use:melt={$description(id)} class="text-sm opacity-90">
					{data.description}
				</div>
			</div>
			<button
				use:melt={$close(id)}
				class="absolute top-2 right-2 rounded-sm opacity-70 hover:opacity-100 transition-opacity"
				aria-label="close notification"
			>
				<XIcon class="h-4 w-4" />
			</button>
		</div>
	{/each}
</div>
