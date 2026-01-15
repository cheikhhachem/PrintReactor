<script lang="ts">
	import * as Dialog from "$lib/components/ui/dialog";
	import * as Tabs from "$lib/components/ui/tabs";
	import { Button } from "$lib/components/ui/button";
	import { Input } from "$lib/components/ui/input";
	import SelectCombobox from "$lib/components/ui/select-combobox/select-combobox.svelte";
	import { GetFileTypePreferences, SetConverterPreference, GetLanguage } from "$lib/wailsjs/go/main/App";
	import { onMount, onDestroy } from "svelte";
	import { EventsOn, EventsOff } from "$lib/wailsjs/runtime/runtime";
	import Settings from '@lucide/svelte/icons/settings';
	import FileType from '@lucide/svelte/icons/file-type';
	import Info from '@lucide/svelte/icons/info';
	import Search from '@lucide/svelte/icons/search';
	import Languages from '@lucide/svelte/icons/languages';
	import { t, currentLanguage } from '$lib/stores/i18n';
	import type { Language } from '$lib/i18n/translations';

	interface ConverterInfo {
		name: string;
		displayName: string;
		supportedTypes: string[];
		available: boolean;
	}

	interface FileTypePreference {
		fileType: string;
		selectedConverter: string;
		availableConverters: ConverterInfo[];
	}

	let { open = $bindable(false) } = $props();
	
	let preferences = $state<FileTypePreference[]>([]);
	let loading = $state(false);
	let searchQuery = $state('');
	let selectedLanguage = $state<string>('en');
	let previousLanguage = $state<string>('en');
	
	const languageOptions = [
		{ value: 'en', label: 'English' },
		{ value: 'fr', label: 'Français' }
	];

	let filteredPreferences = $derived(
		searchQuery 
			? preferences.filter(pref => 
				pref.fileType.toLowerCase().includes(searchQuery.toLowerCase())
			)
			: preferences
	);
	
	// Watch for language changes and save them
	$effect(() => {
		if (selectedLanguage && selectedLanguage !== previousLanguage) {
			handleLanguageChange(selectedLanguage);
			previousLanguage = selectedLanguage;
		}
	});
	
	// Reload preferences when dialog opens
	$effect(() => {
		if (open) {
			loadPreferences();
		}
	});
	
	async function handleLanguageChange(lang: string) {
		if (lang === 'en' || lang === 'fr') {
			try {
				await currentLanguage.setLanguage(lang as Language);
				selectedLanguage = lang;
				console.log('Language changed to:', lang);
			} catch (error) {
				console.error('Failed to change language:', error);
			}
		}
	}

	onMount(async () => {
		await loadPreferences();
		// Load current language from backend
		try {
			const lang = await GetLanguage();
			if (lang === 'en' || lang === 'fr') {
				selectedLanguage = lang;
				previousLanguage = lang;
			}
		} catch (error) {
			console.error('Failed to load language:', error);
		}
		
		// Listen for converters being ready and reload preferences
		EventsOn('converters:ready', async () => {
			console.log('Converters ready, reloading preferences...');
			await loadPreferences();
		});
	});
	
	onDestroy(() => {
		EventsOff('converters:ready');
	});

	async function loadPreferences() {
		try {
			loading = true;
			preferences = await GetFileTypePreferences();
		} catch (error) {
			console.error($t.failedToLoadConverters + ':', error);
		} finally {
			loading = false;
		}
	}

	async function handleConverterChange(fileType: string, converterName: string) {
		try {
			await SetConverterPreference(fileType, converterName);
			console.log(`Set ${fileType} converter to ${converterName}`);
		} catch (error) {
			console.error($t.failedToSetConverter + ':', error);
			// Reload to revert UI
			await loadPreferences();
		}
	}

	function getConverterOptions(pref: FileTypePreference) {
		return pref.availableConverters.map(conv => ({
			value: conv.name,
			label: conv.displayName
		}));
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-w-4xl max-h-[80vh] flex flex-col">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				<Settings class="w-5 h-5" />
				{$t.settings}
			</Dialog.Title>
			<Dialog.Description>
				{$t.settingsDescription}
			</Dialog.Description>
		</Dialog.Header>

		<Tabs.Root value="general" class="flex-1 flex flex-col overflow-hidden">
			<Tabs.List class="grid w-full grid-cols-3">
				<Tabs.Trigger value="general">
					<Settings class="w-4 h-4 mr-2" />
					{$t.general}
				</Tabs.Trigger>
				<Tabs.Trigger value="converters">
					<FileType class="w-4 h-4 mr-2" />
					{$t.converters}
				</Tabs.Trigger>
				<Tabs.Trigger value="about">
					<Info class="w-4 h-4 mr-2" />
					{$t.about}
				</Tabs.Trigger>
			</Tabs.List>

			<Tabs.Content value="general" class="flex-1 overflow-auto p-4">
				<div class="space-y-4">
					<div class="space-y-2">
						<h3 class="text-sm font-semibold text-muted-foreground uppercase tracking-wider">
							{$t.generalSettings}
						</h3>
						<p class="text-sm text-muted-foreground">
							{$t.generalSettingsDescription}
						</p>
					</div>
					
					<!-- Language Selector -->
					<div class="space-y-3 mt-6">
						<div class="flex items-center gap-2 text-sm font-medium">
							<Languages class="w-4 h-4" />
							{$t.language}
						</div>
						<SelectCombobox
							options={languageOptions}
							bind:value={selectedLanguage}
							placeholder={$t.selectLanguage}
							class="w-full max-w-xs"
						/>
					</div>
				</div>
			</Tabs.Content>

			<Tabs.Content value="converters" class="flex-1 overflow-auto space-y-4 p-4">
				<div class="space-y-3">
					<h3 class="text-sm font-semibold text-muted-foreground uppercase tracking-wider">
						{$t.fileTypeConverters}
					</h3>
					
					<!-- Search Field -->
					<div class="relative">
						<Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
						<Input
							type="text"
							placeholder={$t.searchFileTypes}
							bind:value={searchQuery}
							class="pl-9"
						/>
					</div>
				</div>

				{#if loading}
					<div class="flex items-center justify-center py-8">
						<div class="text-muted-foreground">{$t.loadingConverters}</div>
					</div>
				{:else if filteredPreferences.length === 0}
					<div class="flex items-center justify-center py-8">
						<div class="text-muted-foreground">
							{searchQuery ? $t.noMatchingFileTypes : $t.noConvertersAvailable}
						</div>
					</div>
				{:else}
					<div class="space-y-2">
						{#each filteredPreferences as pref (pref.fileType)}
							<div class="flex items-center gap-3 px-3 py-2 border rounded-md bg-card hover:bg-accent/5 transition-colors">
								<div class="w-16">
									<span class="font-mono font-medium text-sm uppercase">
										.{pref.fileType}
									</span>
								</div>
								<div class="flex-1">
									<SelectCombobox
										options={getConverterOptions(pref)}
										value={pref.selectedConverter}
										placeholder={$t.selectConverter}
										onValueChange={(value) => value && handleConverterChange(pref.fileType, value)}
										class="h-9"
									/>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</Tabs.Content>

			<Tabs.Content value="about" class="flex-1 overflow-auto p-4">
				<div class="space-y-4">
					<div class="space-y-2">
						<h3 class="text-lg font-bold">{$t.appName}</h3>
						<p class="text-sm text-muted-foreground">
							{$t.aboutDescription}
						</p>
					</div>
					<div class="space-y-2">
						<div class="text-sm">
							<span class="font-semibold">{$t.version}:</span> <span class="text-orange-500 font-semibold">v1.0.0-beta.1</span>
						</div>
						<div class="text-sm">
							<span class="font-semibold">{$t.framework}:</span> Wails v2 + Svelte 5
						</div>
						<div class="text-sm">
							<span class="font-semibold">Developer:</span> <a href="https://hachem.pro" target="_blank" class="text-primary hover:underline">Cheikh Hachem</a>
						</div>
					</div>
				</div>
			</Tabs.Content>
		</Tabs.Root>

		<Dialog.Footer>
			<Button variant="outline" onclick={() => open = false}>{$t.close}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
