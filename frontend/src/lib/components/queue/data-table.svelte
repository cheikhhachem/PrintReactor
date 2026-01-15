<script lang="ts">
  import {
    createSvelteTable,
    FlexRender,
  } from "$lib/components/ui/data-table";
  import {
      getCoreRowModel,
      getSortedRowModel,
    type SortingState,
    type RowSelectionState,
    type ColumnSizingState,
    type ColumnPinningState,
    type VisibilityState,
  } from "@tanstack/table-core";
  import { queue } from "$lib/stores/queue";
  import { columns } from "./columns";
  import { Card } from "$lib/components/ui/card";
  import * as Table from "$lib/components/ui/table";
  import * as ContextMenu from "$lib/components/ui/context-menu";
  import type { FileItem } from "$lib/types";
  import { cn } from "$lib/utils";
  import { AddToQueue, RemoveFromQueue, ClearQueue, ClearQueueByStatus, ResetQueueStatus, GetQueue } from "$lib/wailsjs/go/main/App";
  import { OnFileDrop, OnFileDropOff } from "$lib/wailsjs/runtime/runtime";
  import { onMount, onDestroy } from "svelte";
  import { t } from '$lib/stores/i18n';

  // Export sorted IDs for printing in UI order
  let { sortedIds = $bindable<string[]>([]) } = $props();

  let sorting = $state<SortingState>([]);
  let rowSelection = $state<RowSelectionState>({});
  let columnSizing = $state<ColumnSizingState>({});
  let columnPinning = $state<ColumnPinningState>({
      left: ['select', 'index', 'status']
  });
  let columnVisibility = $state<VisibilityState>({});

  const table = createSvelteTable({
    get data() { return $queue },
    columns,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    state: {
        get sorting() { return sorting },
        get rowSelection() { return rowSelection },
        get columnSizing() { return columnSizing },
        get columnPinning() { return columnPinning },
        get columnVisibility() { return columnVisibility },
    },
    onSortingChange: (updater) => {
        if (typeof updater === 'function') {
            sorting = updater(sorting);
        } else {
            sorting = updater;
        }
    },
    onRowSelectionChange: (updater) => {
        if (typeof updater === 'function') {
            rowSelection = updater(rowSelection);
        } else {
            rowSelection = updater;
        }
    },
    onColumnSizingChange: (updater) => {
        if (typeof updater === 'function') {
            columnSizing = updater(columnSizing);
        } else {
            columnSizing = updater;
        }
    },
    onColumnPinningChange: (updater) => {
        if (typeof updater === 'function') {
            columnPinning = updater(columnPinning);
        } else {
            columnPinning = updater;
        }
    },
    onColumnVisibilityChange: (updater) => {
        if (typeof updater === 'function') {
            columnVisibility = updater(columnVisibility);
        } else {
            columnVisibility = updater;
        }
    },
    enableRowSelection: true,
    enableColumnResizing: true,
    columnResizeMode: 'onChange',
    enablePinning: true,
    getRowId: (row) => row.id,
    defaultColumn: {
        minSize: 100,
    },
  });

  let isResizing = $derived(table.getState().columnSizingInfo.isResizingColumn);

  // Update sorted IDs whenever sorting changes
  $effect(() => {
    const rows = table.getSortedRowModel().rows;
    sortedIds = rows.map(row => row.original.id);
  });

  let pinnedOffsets = $derived.by(() => {
      const headers = table.getFlatHeaders();
      let style = '';
      for (const header of headers) {
          if (header.column.getIsPinned()) {
              style += `--col-${header.column.id}-start: ${header.column.getStart()}px;`;
          }
      }
      return style;
  });

  let contextRow = $state<Row<FileItem> | null>(null);
  let isDraggingOver = $state(false);
  let isProcessingFiles = $state(false);

  // Setup Wails drag and drop
  onMount(() => {
    OnFileDrop(async (x: number, y: number, paths: string[]) => {
      isDraggingOver = false;
      
      if (paths && paths.length > 0) {
        isProcessingFiles = true;
        try {
          await AddToQueue(paths);
          await loadQueue();
        } catch (error) {
          console.error($t.failedToAddFiles + ':', error);
        } finally {
          isProcessingFiles = false;
        }
      }
    }, false);

    // Add drag enter/leave listeners for visual feedback
    const dropZone = document.querySelector('[data-drop-zone]');
    if (dropZone) {
      dropZone.addEventListener('dragenter', () => {
        isDraggingOver = true;
      });
      
      dropZone.addEventListener('dragover', (e) => {
        e.preventDefault();
      });
      
      dropZone.addEventListener('dragleave', (e) => {
        if (e.target === dropZone) {
          isDraggingOver = false;
        }
      });
      
      dropZone.addEventListener('drop', () => {
        isDraggingOver = false;
      });
    }
  });

  onDestroy(() => {
    OnFileDropOff();
  });

  async function loadQueue() {
    try {
      const items = await GetQueue();
      queue.set(items || []);
    } catch (error) {
      console.error($t.failedToLoadQueue + ':', error);
    }
  }

  async function removeSelected() {
      const selectedRows = table.getSelectedRowModel().rows;
      const ids = selectedRows.map(r => r.original.id);
      
      try {
        await RemoveFromQueue(ids);
        await loadQueue();
        rowSelection = {};
      } catch (error) {
        console.error($t.failedToClearQueue + ':', error);
      }
  }

  async function removePrinted() {
      try {
        await ClearQueueByStatus('done');
        await loadQueue();
      } catch (error) {
        console.error($t.failedToClearPrinted + ':', error);
      }
  }

  async function clearList() {
      try {
        await ClearQueue();
        await loadQueue();
        rowSelection = {};
      } catch (error) {
        console.error($t.failedToClearQueue + ':', error);
      }
  }

  async function resetStatus() {
      const selectedRows = table.getSelectedRowModel().rows;
      const ids = selectedRows.length > 0 ? selectedRows.map(r => r.original.id) : [];
      
      try {
        await ResetQueueStatus(ids);
        await loadQueue();
      } catch (error) {
        console.error($t.failedToResetStatus + ':', error);
      }
  }

  $effect(() => {
    if (isResizing) {
      document.body.classList.add('cursor-col-resize', 'select-none');
    } else {
      document.body.classList.remove('cursor-col-resize', 'select-none');
    }
  });
</script>

<div class="flex flex-col h-full overflow-hidden gap-2">
  <Card class="flex-1 min-h-0 p-0 flex flex-col overflow-hidden border rounded-md bg-background">
      <ContextMenu.Root>
      <ContextMenu.Trigger asChild>
      {#snippet child({ props })}
      <div 
          class="flex-1 relative flex flex-col overflow-hidden"
          role="region"
          aria-label={$t.fileQueue}
          data-drop-zone
          style="--wails-drop-target: drop;"
          {...props}
      >
        {#if isDraggingOver}
          <div 
            class="absolute inset-0 bg-primary/10 border-2 border-primary border-dashed z-50 flex items-center justify-center backdrop-blur-[2px] pointer-events-none"
            role="dialog"
            aria-label={$t.dropZoneLabel}
          >
            <div class="text-center">
              <span class="text-2xl font-bold text-primary">{$t.dropFilesHere}</span>
              <p class="text-sm text-muted-foreground mt-2">{$t.foldersWillBeScanned}</p>
            </div>
          </div>
        {/if}

        {#if isProcessingFiles}
          <div 
            class="absolute inset-0 bg-background/80 z-50 flex items-center justify-center backdrop-blur-sm"
            role="dialog"
            aria-label="Processing files"
          >
            <div class="text-center">
              <div class="inline-block h-12 w-12 animate-spin rounded-full border-4 border-solid border-primary border-r-transparent mb-4"></div>
              <p class="text-lg font-semibold text-foreground">{$t.processingFiles}</p>
              <p class="text-sm text-muted-foreground mt-2">{$t.pleaseWait}</p>
            </div>
          </div>
        {/if}
      
        <div class="flex-1 overflow-auto w-full">
            <table class="w-full caption-bottom text-sm table-fixed border-collapse select-none" style={pinnedOffsets}>
              <colgroup>
            {#each table.getFlatHeaders() as header (header.id)}
              <col style="width: {header.getSize()}px" />
            {/each}
            <col class="w-full" />
          </colgroup>
          <Table.Header class="sticky top-0 bg-background z-30">
            {#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
              <Table.Row>
                {#each headerGroup.headers as header (header.id)}
                  <Table.Head 
                      class={cn(
                          "relative group p-0",
                          header.column.getIsPinned() && "sticky z-40 !bg-background after:absolute after:inset-0 after:z-0 after:pointer-events-none group-hover:after:bg-muted/50"
                      )}
                      style={header.column.getIsPinned() ? `left: var(--col-${header.column.id}-start)` : undefined}
                  >
                    {#if !header.isPlaceholder}
                      <div class="relative z-10">
                        <FlexRender
                          content={header.column.columnDef.header}
                          context={header.getContext()}
                        />
                      </div>
                      {#if header.column.getCanResize()}
                      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
                      <div
                          onmousedown={(e) => {
                              header.getResizeHandler()(e);
                          }}
                          ontouchstart={(e) => {
                              header.getResizeHandler()(e);
                          }}
                          class="absolute -right-1 top-0 z-50 h-full w-2.5 cursor-col-resize touch-none select-none bg-border opacity-0 group-hover:opacity-100 transition-opacity {header.column.getIsResizing() ? 'bg-primary opacity-100' : ''}"
                          role="separator"
                          aria-label={$t.resizeColumn}
                      ></div>
                      {/if}
                    {/if}
                  </Table.Head>
                {/each}
                <Table.Head class="p-0 border-l"></Table.Head>
              </Table.Row>
            {/each}
          </Table.Header>
          <Table.Body>
            {#if $queue.length === 0}
               <Table.Row>
                  <Table.Cell colspan={columns.length + 1} class="h-24 text-center">
                      {$t.dragAndDropFiles}
                  </Table.Cell>
               </Table.Row>
            {:else}
                {#each table.getRowModel().rows as row (row.id)}
                   <Table.Row 
                      class="group"
                      data-state={row.getIsSelected() && "selected"} 
                      oncontextmenu={() => contextRow = row}
                   >
                      {#each row.getVisibleCells() as cell}
                          <Table.Cell
                          class={cn(
                              cell.column.getIsPinned() && "sticky z-20 !bg-background after:absolute after:inset-0 after:z-0 after:pointer-events-none group-hover:after:bg-muted/50 group-data-[state=selected]:after:bg-muted",
                              "p-0"
                          )}
                          style={cell.column.getIsPinned() ? `left: var(--col-${cell.column.id}-start)` : undefined}
                      >
                          <div 
                            class={cn("relative z-10 w-full truncate min-w-0 px-4 py-2", cell.column.columnDef.meta?.className)}
                            title={typeof cell.getValue() === 'string' ? cell.getValue() as string : undefined}
                          >
                              <FlexRender content={cell.column.columnDef.cell} context={cell.getContext()} />
                          </div>
                      </Table.Cell>
                      {/each}
                      <Table.Cell class="p-0 border-l"></Table.Cell>
                   </Table.Row>
                {/each}
            {/if}
          </Table.Body>
        </table>
        </div>
      </div>
      {/snippet}
      </ContextMenu.Trigger>
      <ContextMenu.Content>
          <ContextMenu.Item onclick={() => contextRow && console.log('Print', contextRow.original)}>{$t.printItem}</ContextMenu.Item>
          <ContextMenu.Separator />
          <ContextMenu.Item onclick={removeSelected} disabled={Object.keys(rowSelection).length === 0}>{$t.removeSelectedItems}</ContextMenu.Item>
          <ContextMenu.Item onclick={removePrinted}>{$t.removePrintedItems}</ContextMenu.Item>
          <ContextMenu.Item onclick={clearList}>{$t.clearList}</ContextMenu.Item>
          <ContextMenu.Separator />
          <ContextMenu.Item onclick={resetStatus}>{$t.resetItemStatuses}</ContextMenu.Item>
          <ContextMenu.Item onclick={() => console.log('Insert')}>{$t.insertFiles}</ContextMenu.Item>
          <ContextMenu.Separator />
          <ContextMenu.Sub>
              <ContextMenu.SubTrigger>{$t.showHideColumns}</ContextMenu.SubTrigger>
              <ContextMenu.SubContent>
                  {#each table.getAllColumns() as column}
                      {#if column.getCanHide()}
                           <ContextMenu.CheckboxItem
                              checked={column.getIsVisible()}
                              onCheckedChange={(val) => column.toggleVisibility(!!val)}
                           >
                              {column.id}
                           </ContextMenu.CheckboxItem>
                      {/if}
                  {/each}
              </ContextMenu.SubContent>
          </ContextMenu.Sub>
      </ContextMenu.Content>
      </ContextMenu.Root>
  </Card>
</div>
