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
    <div className={cn("w-full overflow-auto rounded-[2px] border border-[#d1d1d1]", className)}>
      <table className="erp-data-table w-full border-collapse bg-white text-[13px] text-[#202020]">
        <thead className="sticky top-0 z-[1] bg-[#f3f3f3]">
          {table.getHeaderGroups().map((group) => (
            <tr key={group.id} className="border-b border-[#d6d6d6]">
              {group.headers.map((header) => (
                <th
                  key={header.id}
                  colSpan={header.colSpan}
                  className="h-8 whitespace-nowrap border-b border-[#d6d6d6] px-2 text-left align-middle text-[12px] font-semibold text-[#424242]"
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
                className="h-[var(--erp-row-height)] border-b border-[#ededed] transition-colors last:border-0 hover:bg-[#f2f7fc]"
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
                className="h-16 px-3 text-center text-xs text-[#626262]"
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
