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
  columns: ColumnDef<TData, any>[];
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
    <div className={cn("erp-data-table-container", className)}>
      <table className="erp-data-table">
        <thead>
          {table.getHeaderGroups().map((group) => (
            <tr key={group.id} className="erp-data-table-row">
              {group.headers.map((header) => (
                <th key={header.id} colSpan={header.colSpan} className="erp-data-table-header-cell">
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
                className="erp-data-table-row"
              >
                {row.getVisibleCells().map((cell) => (
                  <td key={cell.id} className="erp-data-table-cell">
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
            ))
          ) : (
            <tr>
              <td colSpan={columns.length} className="erp-data-table-empty">
                {emptyMessage}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}
