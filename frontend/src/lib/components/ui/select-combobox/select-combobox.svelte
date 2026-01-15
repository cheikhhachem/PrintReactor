<script lang="ts">
	import { createCombobox, melt, type ComboboxOptionProps } from '@melt-ui/svelte';
	import CheckIcon from '@lucide/svelte/icons/check';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import { cn } from '$lib/utils.js';
	import { fade } from 'svelte/transition';
	import { flip } from 'svelte/animate';
	import { fly } from 'svelte/transition';
	import { mount, unmount, untrack } from 'svelte';

	type Option = {
		value: string;
		label: string;
		disabled?: boolean;
	};

	type Props = {
		options: Option[];
		value?: string | null;
		placeholder?: string;
		class?: string;
		disabled?: boolean;
		required?: boolean;
		name?: string;
		onValueChange?: (value: string | null) => void;
	};

	let {
		options,
		value = $bindable(null),
		placeholder = 'Select option...',
		class: className,
		disabled = false,
		required = false,
		name,
		onValueChange
	}: Props = $props();

	const {
		elements: { input, menu, option, label },
		states: { open, inputValue, touchedInput, selected },
		helpers: { isSelected }
	} = createCombobox({
		forceVisible: true,
		preventScroll: false,
		positioning: {
			placement: 'bottom',
			fitViewport: true,
			sameWidth: true
		}
	});

	// Keep input showing selected label
	$effect(() => {
		$inputValue = $selected?.label ?? '';
	});

	// Sync bindable value with selected
	$effect(() => {
		const v = value;
		const opts = options; // Track options changes
		untrack(() => {
			if (v !== $selected?.value) {
				if (v) {
					const option = opts.find((opt) => opt.value === v);
					if (option) {
						selected.set({ value: option.value, label: option.label });
					}
				} else {
					selected.set(null);
				}
			}
		});
	});

	// Sync selected value with bindable value
	$effect(() => {
		const s = $selected;
		untrack(() => {
			if (s && s.value !== value) {
				value = s.value as string;
				// Call onValueChange callback if provided
				onValueChange?.(s.value as string);
			} else if (!s && value !== null) {
				value = null;
				// Call onValueChange callback with null if deselected
				onValueChange?.(null);
			}
		});
	});

	const filteredOptions = $derived(
		$touchedInput
			? options.filter(({ label, value }) => {
					const normalizedInput = $inputValue.toLowerCase();
					return (
						label.toLowerCase().includes(normalizedInput) ||
						value.toLowerCase().includes(normalizedInput)
					);
				})
			: options
	);
</script>

<div class={cn('relative w-full', className)}>
	<input type="hidden" {name} {required} value={value || ''} />
	<button
		type="button"
		use:melt={$input}
		class={cn(
			'border-input bg-background selection:bg-primary dark:bg-input/30 selection:text-primary-foreground ring-offset-background placeholder:text-muted-foreground flex h-9 w-full items-center rounded-md border px-3 py-1 pr-9 text-sm shadow-xs transition-[color,box-shadow] outline-none disabled:cursor-not-allowed disabled:opacity-50 text-left',
			'focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px]',
			'aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive',
			!$selected && 'text-muted-foreground'
		)}
		{disabled}
	>
		{$selected?.label || placeholder}
	</button>
	<div class="absolute right-3 top-1/2 -translate-y-1/2 pointer-events-none">
		{#if $open}
			<ChevronUpIcon class="h-4 w-4 opacity-50" />
		{:else}
			<ChevronDownIcon class="h-4 w-4 opacity-50" />
		{/if}
	</div>
</div>

{#if $open}
	<ul
		use:melt={$menu}
		class={cn(
			'z-50 bg-popover text-popover-foreground max-h-[300px] overflow-y-auto rounded-md border shadow-md p-1'
		)}
		transition:fly={{ duration: 150, y: -5 }}
	>
		{#if filteredOptions.length === 0}
			<li class="px-3 py-2 text-sm text-muted-foreground">No options found</li>
		{:else}
			{#each filteredOptions as item (item.value)}
				<li
					use:melt={$option({
						value: item.value,
						label: item.label,
						disabled: item.disabled
					})}
					class={cn(
						'relative flex cursor-pointer select-none items-center rounded-sm px-2 py-1.5 text-sm outline-none transition-colors',
						'hover:bg-accent hover:text-accent-foreground',
						'data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground',
						'data-[disabled]:pointer-events-none data-[disabled]:opacity-50'
					)}
					style="pointer-events: auto;"
					animate:flip={{ duration: 150 }}
				>
					<CheckIcon
						class={cn(
							'mr-2 h-4 w-4',
							$isSelected(item.value) ? 'opacity-100' : 'opacity-0'
						)}
					/>
					<span>{item.label}</span>
				</li>
			{/each}
		{/if}
	</ul>
{/if}