<script module>
    // Store the index of the last interacted row for range selection
    let lastSelectedIndex = -1;
</script>

<script lang="ts">
    import { Checkbox } from "$lib/components/ui/checkbox";
    import type { Row, Table } from "@tanstack/table-core";
    import type { FileItem } from "$lib/types";

    interface Props {
        row: Row<FileItem>;
        table: Table<FileItem>;
    }

    let { row, table }: Props = $props();

    function handleClick(e: MouseEvent) {
        if (e.shiftKey) {
            // Prevent default browser text selection and potential double-toggling
            e.preventDefault();
            
            // If no previous selection anchor, set current row as anchor and select it
            if (lastSelectedIndex === -1) {
                lastSelectedIndex = row.index;
                row.toggleSelected(true);
                return;
            }

            const start = Math.min(lastSelectedIndex, row.index);
            const end = Math.max(lastSelectedIndex, row.index);
            const rows = table.getRowModel().rows;
            
            // Select all rows in the range
            // We force selection to true for the range (standard behavior)
            for (let i = start; i <= end; i++) {
                rows[i].toggleSelected(true);
            }
            
            // We do NOT update lastSelectedIndex here to preserve the original anchor
            // allowing the user to extend the selection with subsequent Shift+Clicks
        } else {
            // Normal click sets the new anchor
            lastSelectedIndex = row.index;
            // We allow the default behavior (onCheckedChange) to handle the toggle
        }
    }

    function handleCheckedChange(v: boolean | "indeterminate") {
        // Only handle normal toggles here
        // Shift-clicks are fully handled in handleClick
        row.toggleSelected(!!v);
    }
</script>

<div class="flex items-center justify-center">
    <Checkbox
        checked={row.getIsSelected()}
        onCheckedChange={handleCheckedChange}
        onclick={handleClick}
        aria-label="Select row"
    />
</div>
