<script lang="ts">
	import './app.css';
	import { ModeWatcher } from 'mode-watcher';
	import DarkModeToggle from '$lib/components/shared/dark-mode-toggle.svelte';
	import SettingsDialog from '$lib/components/shared/settings-dialog.svelte';
	import ButtonWithTooltip from '$lib/components/shared/button-with-tooltip.svelte';
	import DataTable from '$lib/components/queue/data-table.svelte';
	import SelectCombobox from '$lib/components/ui/select-combobox/select-combobox.svelte';
	import { Button } from '$lib/components/ui/button';
	import { TooltipProvider } from '$lib/components/ui/tooltip';
    import { queue } from '$lib/stores/queue';
    import * as Dialog from "$lib/components/ui/dialog";
    import Printer from '@lucide/svelte/icons/printer';
    import Settings from '@lucide/svelte/icons/settings';
    import Play from '@lucide/svelte/icons/play';
    import Pause from '@lucide/svelte/icons/pause';
    import RotateCw from '@lucide/svelte/icons/rotate-cw';
    import FileInput from '@lucide/svelte/icons/file-input';
    import FolderPlus from '@lucide/svelte/icons/folder-plus';
    import FilePlus from '@lucide/svelte/icons/file-plus';
    import { onMount } from 'svelte';
    import { ReadPrinterNames, GetDefaultPrinter, OpenPrinterPreferences } from '$lib/wailsjs/go/printer/Service';
    import { GetQueue, ClearQueueByStatus, ResetQueueStatus, ClearQueue, StartPrinting, StopPrinting, IsPrinting, OpenFileDialog, OpenFolderDialog } from '$lib/wailsjs/go/main/App';
    import { EventsOn } from '$lib/wailsjs/runtime/runtime';
    import { t } from '$lib/stores/i18n';

    let sortedIds = $state<string[]>([]);

    let selectedPrinter = $state<string | null>(null);
    let printers = $state<{ value: string, label: string }[]>([]);

    onMount(async () => {
        try {
            const names = await ReadPrinterNames();
            printers = names.map(name => ({ value: name, label: name }));
            
            const defaultPrinter = await GetDefaultPrinter();
            if (defaultPrinter) {
                selectedPrinter = defaultPrinter;
            }

            // Load queue from backend
            await loadQueue();

            // Throttle queue updates to prevent UI freezing
            let updateTimeout: number | null = null;
            let pendingUpdate = false;

            // Listen for queue updates from backend (throttled)
            EventsOn('queue:updated', () => {
                // Mark that we have a pending update
                pendingUpdate = true;

                // If we already have a timeout scheduled, don't create another
                if (updateTimeout !== null) return;

                // Schedule update after 150ms
                updateTimeout = window.setTimeout(async () => {
                    if (pendingUpdate) {
                        await loadQueue();
                        pendingUpdate = false;
                    }
                    updateTimeout = null;
                }, 150);
            });

            // Listen for print completion
            EventsOn('print:completed', async () => {
                isPrinting = false;
                isPaused = false;
                showReport = true;
                // Clear any pending throttled updates
                if (updateTimeout !== null) {
                    window.clearTimeout(updateTimeout);
                    updateTimeout = null;
                }
                await loadQueue();
            });
        } catch (error) {
            console.error($t.failedToLoadPrinters + ':', error);
        }
    });

    async function loadQueue() {
        try {
            const items = await GetQueue();
            queue.set(items || []);
        } catch (error) {
            console.error($t.failedToLoadQueue + ':', error);
        }
    }

    async function addFiles() {
        try {
            await OpenFileDialog();
            await loadQueue();
        } catch (error) {
            console.error($t.failedToAddFiles + ':', error);
        }
    }

    async function addFolder() {
        try {
            await OpenFolderDialog();
            await loadQueue();
        } catch (error) {
            console.error($t.failedToAddFolder + ':', error);
        }
    }

    let isPrinting = $state(false);
    let isPaused = $state(false);
    let showReport = $state(false);
    let showSettings = $state(false);

    let totalFiles = $derived($queue.length);
    let completedFiles = $derived($queue.filter(f => f.status === 'done').length);
    let failedFiles = $derived($queue.filter(f => f.status === 'error').length);
    let progress = $derived(totalFiles === 0 ? 0 : ((completedFiles + failedFiles) / totalFiles) * 100);

    async function processQueue() {
        if (!selectedPrinter) {
            alert($t.pleasSelectPrinterFirst);
            return;
        }

        try {
            await StartPrinting(selectedPrinter, sortedIds);
            isPrinting = true;
            isPaused = false;
        } catch (error) {
            console.error($t.failedToStartPrinting + ':', error);
            alert($t.failedToStartPrinting + ': ' + error);
        }
    }

    async function stopQueue() {
        try {
            await StopPrinting();
            isPrinting = false;
            isPaused = false;
        } catch (error) {
            console.error($t.failedToStopPrinting + ':', error);
        }
    }

    async function togglePrint() {
        if (!isPrinting) {
            await processQueue();
        } else {
            await stopQueue();
        }
    }

    async function clearPrinted() {
        try {
            await ClearQueueByStatus('done');
            await loadQueue();
            showReport = false;
        } catch (error) {
            console.error($t.failedToClearPrinted + ':', error);
        }
    }

    async function resetStatus() {
        try {
            await ResetQueueStatus([]);
            await loadQueue();
            showReport = false;
        } catch (error) {
            console.error($t.failedToResetStatus + ':', error);
        }
    }

    async function clearAll() {
        try {
            await ClearQueue();
            await loadQueue();
            showReport = false;
        } catch (error) {
            console.error($t.failedToClearQueue + ':', error);
        }
    }
</script>

<ModeWatcher />

<TooltipProvider delayDuration={0}>
<div class="flex flex-col h-screen bg-background text-foreground selection:bg-primary/20 font-sans antialiased">
    <!-- 1. Top Bar -->
    <header class="h-14 border-b flex items-center justify-between px-6 bg-card shrink-0 shadow-sm z-20">
        <div class="font-bold text-lg flex items-center gap-2 tracking-tight">
            <div class="w-8 h-8 bg-primary rounded-lg flex items-center justify-center text-primary-foreground shadow-sm">
                <Printer class="w-5 h-5" />
            </div>
            {$t.appName}
        </div>
        <div>
             <DarkModeToggle /> 
        </div>
    </header>

    <!-- 2. Control Ribbon -->
    <div class="h-16 border-b flex items-center px-6 gap-6 bg-muted/30 shrink-0 z-10">
        <!-- Printer Group -->
        <div class="flex items-center gap-2">
             <div class="flex items-center gap-2 w-[280px]">
                <SelectCombobox 
                    options={printers} 
                    bind:value={selectedPrinter} 
                    placeholder={$t.selectPrinter} 
                    class="w-full"
                />
                <ButtonWithTooltip 
                    variant="outline" 
                    size="icon" 
                    class="h-9 w-9 shrink-0" 
                    tooltip={$t.printerProperties}
                    tooltipSide="bottom"
                    disabled={!selectedPrinter}
                    onclick={() => selectedPrinter && OpenPrinterPreferences(selectedPrinter)}
                >
                    <Settings class="w-4 h-4" />
                </ButtonWithTooltip>
             </div>
        </div>

        <div class="w-px h-8 bg-border"></div>



        <!-- Progress Group -->
        <div class="flex-1 flex flex-col justify-center gap-1.5">
            <div class="flex justify-between text-xs font-medium text-muted-foreground">
                <span>{$t.batchProgress}</span>
                <span>{completedFiles} / {totalFiles} {$t.filesCount}</span>
            </div>
            <div class="h-2 w-full bg-secondary rounded-full overflow-hidden">
                <div 
                    class="h-full bg-primary w-0 transition-all duration-300 rounded-full"
                    style="width: {progress}%"
                ></div>
            </div>
        </div>

        <div class="w-px h-8 bg-border"></div>

        <!-- Add Files/Folder Buttons -->
        <div class="flex items-center gap-2">
            <ButtonWithTooltip 
                variant="outline" 
                size="sm" 
                class="gap-2 h-9"
                tooltip={$t.addFiles}
                tooltipSide="bottom"
                onclick={addFiles}
            >
                <FilePlus class="w-4 h-4" />
            </ButtonWithTooltip>
            <ButtonWithTooltip 
                variant="outline" 
                size="sm" 
                class="gap-2 h-9"
                tooltip={$t.addFolder}
                tooltipSide="bottom"
                onclick={addFolder}
            >
                <FolderPlus class="w-4 h-4" />
            </ButtonWithTooltip>
        </div>

        <!-- Action Group -->
        <div class="flex items-center gap-3">
            <ButtonWithTooltip 
                variant="ghost" 
                size="icon" 
                tooltip={$t.appSettings}
                tooltipSide="bottom"
                onclick={() => showSettings = true}
            >
                <Settings class="w-5 h-5" />
            </ButtonWithTooltip>
            <ButtonWithTooltip 
                size="sm"
                class={!isPrinting ? "bg-green-600 hover:bg-green-700 text-white min-w-[140px] font-semibold shadow-sm gap-2 h-9" : "bg-red-500 hover:bg-red-600 text-white min-w-[140px] font-semibold shadow-sm gap-2 h-9"}
                tooltip={!isPrinting ? $t.startPrint : $t.stopPrint}
                tooltipSide="bottom"
                onclick={togglePrint}
                disabled={!selectedPrinter || totalFiles === 0}
            >
                {#if !isPrinting}
                    <Play class="w-4 h-4 fill-current" />
                    {$t.startPrint}
                {:else}
                    <Pause class="w-4 h-4 fill-current" />
                    {$t.stopPrint}
                {/if}
            </ButtonWithTooltip>
        </div>
    </div>

    <!-- 3. File Queue Table -->
    <main class="flex-1 overflow-hidden p-6 flex flex-col bg-muted/10">
        <DataTable bind:sortedIds />
    </main>
</div>
</TooltipProvider>

<Dialog.Root bind:open={showReport}>
  <Dialog.Content class="sm:max-w-[600px]">
    <Dialog.Header>
      <Dialog.Title>{$t.printJobReport}</Dialog.Title>
      <Dialog.Description>
        {$t.printingCompleted}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3 py-4">
        <div class="flex items-center justify-between gap-4 px-1">
            <span class="text-sm text-muted-foreground">{$t.totalFiles}</span>
            <span class="text-2xl font-bold">{totalFiles}</span>
        </div>
        <div class="flex items-center justify-between gap-4 px-1 py-3 bg-green-50 dark:bg-green-950/30 rounded-md">
            <span class="text-sm font-medium text-green-700 dark:text-green-400">{$t.successfullyPrinted}</span>
            <span class="text-2xl font-bold text-green-700 dark:text-green-400">{completedFiles}</span>
        </div>
        <div class="flex items-center justify-between gap-4 px-1">
            <span class="text-sm text-muted-foreground">{$t.failed}</span>
            <span class="text-2xl font-bold text-red-600 dark:text-red-400">{failedFiles}</span>
        </div>
    </div>
    <Dialog.Footer class="flex-col sm:flex-row gap-2">
        <Button variant="outline" class="w-full sm:w-auto order-last sm:order-first sm:mr-auto" onclick={() => showReport = false}>
            {$t.close}
        </Button>
        <div class="flex flex-col sm:flex-row gap-2 w-full sm:w-auto">
            <Button variant="secondary" class="w-full sm:w-auto text-xs sm:text-sm px-3" onclick={resetStatus}>
                {$t.resetStatus}
            </Button>
            <Button variant="destructive" class="w-full sm:w-auto text-xs sm:text-sm px-3" onclick={clearPrinted}>
                {$t.clearPrinted}
            </Button>
            <Button variant="destructive" class="w-full sm:w-auto text-xs sm:text-sm px-3" onclick={clearAll}>
                {$t.clearAll}
            </Button>
        </div>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<SettingsDialog bind:open={showSettings} />
