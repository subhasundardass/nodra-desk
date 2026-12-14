import {
  flexRender,
  getCoreRowModel,
  getSortedRowModel,
  useReactTable,
  type ColumnDef,
  type Row,
  type SortingState,
} from "@tanstack/react-table";
import { useState } from "react";

import { cn } from "../../lib/utils";

export interface DataTableProps<TData> {
  columns: ColumnDef<TData, unknown>[];
  data: TData[];
  getRowId?: (row: TData, index: number) => string;
  emptyMessage?: string;
  className?: string;
  onRowDoubleClick?: (row: TData) => void;
}

export function DataTable<TData>({
  columns,
  data,
  getRowId,
  emptyMessage = "No records found.",
  className,
  onRowDoubleClick,
}: DataTableProps<TData>) {
  const [sorting, setSorting] = useState<SortingState>([]);
  const table = useReactTable({
    data,
    columns,
    state: { sorting },
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getRowId,
  });

  return (
    <div className={cn("w-full overflow-auto rounded-md border border-border", className)}>
      <table className="w-full caption-bottom border-collapse text-xs">
        <thead className="sticky top-0 z-[1] bg-muted">
          {table.getHeaderGroups().map((group) => (
            <tr key={group.id} className="border-b border-border">
              {group.headers.map((header) => (
                <th
                  key={header.id}
                  colSpan={header.colSpan}
                  className="h-8 whitespace-nowrap px-2 text-left align-middle text-[10px] font-semibold uppercase tracking-wide text-muted-foreground"
                >
                  {header.isPlaceholder ? null : flexRender(
                    header.column.columnDef.header,
                    header.getContext(),
                  )}
                </th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {table.getRowModel().rows.length ? (
            table.getRowModel().rows.map((row: Row<TData>) => (
              <tr
                key={row.id}
                onDoubleClick={() => onRowDoubleClick?.(row.original)}
                className="h-[var(--erp-row-height)] border-b border-border/70 transition-colors last:border-0 hover:bg-accent/60"
              >
                {row.getVisibleCells().map((cell) => (
                  <td key={cell.id} className="whitespace-nowrap px-2 py-1 align-middle">
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
            ))
          ) : (
            <tr>
              <td
                colSpan={columns.length}
                className="h-16 px-3 text-center text-xs text-muted-foreground"
              >
                {emptyMessage}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}
