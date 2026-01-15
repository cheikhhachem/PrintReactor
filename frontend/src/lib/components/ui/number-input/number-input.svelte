<script lang="ts">
	import { cn } from '$lib/utils.js';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import MinusIcon from '@lucide/svelte/icons/minus';

	type Props = {
		value?: number;
		min?: number;
		max?: number;
		step?: number;
		placeholder?: string;
		class?: string;
		disabled?: boolean;
		name?: string;
		id?: string;
	};

	let {
		value = $bindable(1),
		min = 1,
		max = Infinity,
		step = 1,
		placeholder = '1',
		class: className,
		disabled = false,
		name,
		id
	}: Props = $props();

	function increment() {
		if (disabled) return;
		value = Math.min(max, value + step);
	}

	function decrement() {
		if (disabled) return;
		value = Math.max(min, value - step);
	}

	function handleInput(e: Event) {
		const input = e.target as HTMLInputElement;
		const parsed = parseInt(input.value);
		if (!isNaN(parsed)) {
			value = Math.max(min, Math.min(max, parsed));
		}
	}

	function handleBlur() {
		// Ensure value is within bounds
		if (isNaN(value) || value < min) {
			value = min;
		} else if (value > max) {
			value = max;
		}
	}

	function handleKeyDown(e: KeyboardEvent) {
		// Arrow up
		if (e.key === 'ArrowUp') {
			e.preventDefault();
			increment();
		}
		// Arrow down
		else if (e.key === 'ArrowDown') {
			e.preventDefault();
			decrement();
		}
		// Allow: backspace, delete, tab, escape, enter
		else if (
			[8, 9, 27, 13, 46].indexOf(e.keyCode) !== -1 ||
			// Allow: Ctrl+A, Ctrl+C, Ctrl+V, Ctrl+X
			(e.keyCode === 65 && e.ctrlKey === true) ||
			(e.keyCode === 67 && e.ctrlKey === true) ||
			(e.keyCode === 86 && e.ctrlKey === true) ||
			(e.keyCode === 88 && e.ctrlKey === true) ||
			// Allow: home, end, left, right
			(e.keyCode >= 35 && e.keyCode <= 39)
		) {
			return;
		}
		// Ensure that it is a number and stop the keypress
		if (
			(e.shiftKey || e.keyCode < 48 || e.keyCode > 57) &&
			(e.keyCode < 96 || e.keyCode > 105)
		) {
			e.preventDefault();
		}
	}
</script>

<div class={cn('relative flex items-center', className)}>
	<input type="hidden" {name} value={value} />
	
	<button
		type="button"
		onclick={decrement}
		disabled={disabled || value <= min}
		class={cn(
			'flex h-9 w-9 items-center justify-center rounded-l-md border border-r-0',
			'border-input bg-background hover:bg-accent hover:text-accent-foreground',
			'transition-colors disabled:cursor-not-allowed disabled:opacity-50',
			'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1'
		)}
	>
		<MinusIcon class="h-3.5 w-3.5" />
	</button>

	<input
		{id}
		type="text"
		inputmode="numeric"
		bind:value
		{placeholder}
		{disabled}
		oninput={handleInput}
		onblur={handleBlur}
		onkeydown={handleKeyDown}
		class={cn(
			'border-input bg-background selection:bg-primary dark:bg-input/30 selection:text-primary-foreground ring-offset-background placeholder:text-muted-foreground',
			'flex h-9 w-full border-y px-3 py-1 text-sm text-center shadow-xs transition-[color,box-shadow] outline-none',
			'disabled:cursor-not-allowed disabled:opacity-50',
			'focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px]',
			'aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive',
			// Hide number input arrows
			'[appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none'
		)}
	/>

	<button
		type="button"
		onclick={increment}
		disabled={disabled || value >= max}
		class={cn(
			'flex h-9 w-9 items-center justify-center rounded-r-md border border-l-0',
			'border-input bg-background hover:bg-accent hover:text-accent-foreground',
			'transition-colors disabled:cursor-not-allowed disabled:opacity-50',
			'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1'
		)}
	>
		<PlusIcon class="h-3.5 w-3.5" />
	</button>
</div>
