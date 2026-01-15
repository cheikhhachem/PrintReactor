import type { ColumnDef } from "@tanstack/table-core";
import { renderComponent } from "$lib/components/ui/data-table";
import type { FileItem } from "$lib/types";
import { Checkbox } from "$lib/components/ui/checkbox";
import StatusCell from "./status-cell.svelte";
import TypeCell from "./type-cell.svelte";
import SelectCell from "./select-cell.svelte";
import IndexCell from "./index-cell.svelte";
import DataTableColumnHeader from "./data-table-column-header.svelte";
import { get } from 'svelte/store';
import { t } from '$lib/stores/i18n';

export const columns: ColumnDef<FileItem>[] = [
  {
    id: "select",
    header: ({ table }) => {
      const translations = get(t);
      return renderComponent(Checkbox, {
        checked: table.getIsAllPageRowsSelected(),
        indeterminate: table.getIsSomePageRowsSelected() && !table.getIsAllPageRowsSelected(),
        onCheckedChange: (value) => table.toggleAllPageRowsSelected(!!value),
        "aria-label": translations.selectAll,
        class: "ml-3",
      });
    },
    cell: ({ row, table }) =>
      renderComponent(SelectCell, { row, table }),
    enableSorting: false,
    enableHiding: false,
    enableResizing: false,
    size: 40,
    minSize: 40,
    maxSize: 40,
  },
  {
    id: "index",
    accessorFn: (row, index) => index + 1,
    header: ({ column }) => renderComponent(DataTableColumnHeader, { column, title: "#" }),
    cell: ({ row }) => renderComponent(IndexCell, { index: row.index }),
    size: 50,
    minSize: 50,
    maxSize: 50,
    enableSorting: true,
    enableHiding: false,
    enableResizing: false,
  },
  {
    accessorKey: "status",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.status });
    },
    cell: ({ row }) => renderComponent(StatusCell, { status: row.getValue("status") }),
    size: 100,
    enableResizing: false,
  },
  {
    accessorKey: "type",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.type });
    },
    cell: ({ row }) => renderComponent(TypeCell, { type: row.getValue("type") }),
    size: 80,
    enableResizing: false,
  },
  {
    accessorKey: "filename",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.name });
    },
    size: 450,
    meta: {
      className: "font-medium"
    }
  },
  {
    accessorKey: "path",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.location });
    },
    size: 300,
    meta: {
      className: "text-muted-foreground"
    }
  },
  {
    accessorKey: "copies",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.copies });
    },
    size: 80,
  },
  {
    accessorKey: "pageRange",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.pages });
    },
    size: 100,
  },
  {
    accessorKey: "size",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.size });
    },
    size: 100,
  },
  {
    accessorKey: "editDate",
    header: ({ column }) => {
      const translations = get(t);
      return renderComponent(DataTableColumnHeader, { column, title: translations.date });
    },
    size: 120,
  },
];
