<script lang="ts">
	import ButtonWithTooltip from './button-with-tooltip.svelte';
	import { setMode } from 'mode-watcher';
	import SunIcon from '@lucide/svelte/icons/sun';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import MonitorIcon from '@lucide/svelte/icons/monitor';
	import { onMount } from 'svelte';
	import { GetTheme, SetTheme } from '$lib/wailsjs/go/main/App';
	import { t } from '$lib/stores/i18n';

	let currentMode = $state<'light' | 'dark' | 'system'>('system');

	let tooltipText = $derived(
		currentMode === 'light' ? $t.themeLightMode :
		currentMode === 'dark' ? $t.themeDarkMode :
		$t.themeSystemMode
	);

	onMount(async () => {
		// Load theme from backend
		try {
			const theme = await GetTheme();
			if (theme === 'light' || theme === 'dark' || theme === 'system') {
				currentMode = theme;
				setMode(theme);
			}
		} catch (error) {
			console.error('Failed to load theme:', error);
		}
	});

	async function cycleTheme() {
		// Cycle: light → dark → system → light
		let newMode: 'light' | 'dark' | 'system';
		if (currentMode === 'light') {
			newMode = 'dark';
		} else if (currentMode === 'dark') {
			newMode = 'system';
		} else {
			newMode = 'light';
		}
		
		currentMode = newMode;
		setMode(newMode);
		
		// Save to backend
		try {
			await SetTheme(newMode);
		} catch (error) {
			console.error('Failed to save theme:', error);
		}
	}
</script>

<ButtonWithTooltip onclick={cycleTheme} variant="outline" size="icon" tooltip={tooltipText} tooltipSide="bottom">
	{#if currentMode === 'light'}
		<SunIcon class="h-[1.2rem] w-[1.2rem] !transition-all" />
	{:else if currentMode === 'dark'}
		<MoonIcon class="h-[1.2rem] w-[1.2rem] !transition-all" />
	{:else}
		<MonitorIcon class="h-[1.2rem] w-[1.2rem] !transition-all" />
	{/if}
	<span class="sr-only">Toggle theme</span>
</ButtonWithTooltip>

