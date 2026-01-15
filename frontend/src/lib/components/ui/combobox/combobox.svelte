<script lang="ts">
	import { createCombobox, melt, type ComboboxOptionProps } from '@melt-ui/svelte';
	import CheckIcon from '@lucide/svelte/icons/check';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import XIcon from '@lucide/svelte/icons/x';
	import { cn } from '$lib/utils.js';
	import { fade } from 'svelte/transition';
	import { flip } from 'svelte/animate';
	import { untrack } from 'svelte';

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
	};

	let {
		options,
		value = $bindable(null),
		placeholder = 'Type or select...',
		class: className,
		disabled = false,
		required = false,
		name
	}: Props = $props();

	const {
		elements: { input, menu, option },
		states: { open, inputValue, touchedInput, selected },
		helpers: { isSelected }
	} = createCombobox({
		forceVisible: true,
		preventScroll: false
	});

	// Sync input value with selected option when menu closes
	$effect(() => {
		if (!$open) {
			$inputValue = $selected?.label ?? '';
		}
	});

	// Handle blur to reset input if no valid selection
	function handleBlur() {
		// Use timeout to allow option selection to happen first
		setTimeout(() => {
			const selectedLabel = $selected?.label ?? '';
			// If input matches selected label, we're good
			if ($inputValue === selectedLabel) return;
			
			// If menu is closed, we should reset (user clicked outside)
			if (!$open) {
				$inputValue = selectedLabel;
				return;
			}
			
			// If menu is open, check if current input matches any option
			const exactMatch = options.find(opt => opt.label.toLowerCase() === $inputValue.toLowerCase());
			if (!exactMatch) {
				// No match found and user blurred - reset
				$inputValue = selectedLabel;
				open.set(false);
			}
		}, 150);
	}

	// Sync bindable value with selected
	$effect(() => {
		const v = value;
		const opts = options; // Track options
		untrack(() => {
			if (v !== $selected?.value) {
				if (v) {
					const option = opts.find((opt) => opt.value === v);
					if (option) {
						selected.set({ value: option.value, label: option.label });
						$inputValue = option.label;
					}
				} else {
					selected.set(null);
					$inputValue = '';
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
	function clear(e: MouseEvent) {
		e.stopPropagation();
		value = null;
		$inputValue = '';
		selected.set(null);
	}
</script>

<div class={cn('relative w-full', className)}>
	<input type="hidden" {name} {required} value={value || ''} />
	<div class="relative">
		<input
			use:melt={$input}
			onblur={handleBlur}
			class={cn(
				'border-input bg-background selection:bg-primary dark:bg-input/30 selection:text-primary-foreground ring-offset-background placeholder:text-muted-foreground flex h-9 w-full rounded-md border px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none disabled:cursor-not-allowed disabled:opacity-50',
				value ? 'pr-16' : 'pr-9',
				'focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px]',
				'aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive'
			)}
			{placeholder}
			{disabled}
		/>
		{#if value && !disabled}
			<button
				type="button"
				onclick={clear}
				class="absolute right-8 top-1/2 -translate-y-1/2 p-1 text-muted-foreground opacity-50 hover:opacity-100 hover:text-foreground cursor-pointer z-10"
			>
				<XIcon class="h-3.5 w-3.5" />
			</button>
		{/if}
		<button
			type="button"
			tabindex="-1"
			onclick={() => open.update((v) => !v)}
			class="absolute right-0 top-0 bottom-0 px-3 flex items-center justify-center opacity-50 hover:opacity-100 hover:text-foreground cursor-pointer"
		>
			{#if $open}
				<ChevronUpIcon class="h-4 w-4 opacity-50" />
			{:else}
				<ChevronDownIcon class="h-4 w-4 opacity-50" />
			{/if}
		</button>
	</div>
</div>

{#if $open && filteredOptions.length > 0}
	<div
		use:melt={$menu}
		class={cn(
			'bg-popover text-popover-foreground z-50 max-h-[200px] overflow-y-auto rounded-md border shadow-md p-1'
		)}
		style="pointer-events: auto;"
		transition:fade={{ duration: 100 }}
	>
				{#each filteredOptions as item (item.value)}
					<div
						use:melt={$option({
							value: item.value,
							label: item.label,
							disabled: item.disabled
						})}
						class={cn(
							'relative flex cursor-default select-none items-center rounded-sm px-2 py-1.5 text-sm outline-none transition-colors',
							'hover:bg-accent hover:text-accent-foreground',
							'data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground',
							'data-[disabled]:pointer-events-none data-[disabled]:opacity-50'
						)}
						style="pointer-events: auto;"
						animate:flip={{ duration: 150 }}
					>
						<CheckIcon
							class={cn('mr-2 h-4 w-4', $isSelected(item.value) ? 'opacity-100' : 'opacity-0')}
						/>
						<span>{item.label}</span>
			</div>
		{/each}
	</div>
{/if}
