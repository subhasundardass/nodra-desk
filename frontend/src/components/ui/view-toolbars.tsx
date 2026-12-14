import { Check, FileDown, Play, Plus, Printer, RefreshCw, RotateCcw, Search, X } from "lucide-react";
import { Button } from "./button";
import { Input } from "./input";
import { Toolbar } from "./toolbar";

type SearchProps = { searchOpen: boolean; searchTerm: string; onToggleSearch: () => void; onSearchChange: (value: string) => void; onCloseSearch: () => void };

export function ListToolbar({
  onNew, onRefresh, onExport, onPrint, canExport, searchOpen, searchTerm, onToggleSearch, onSearchChange, onCloseSearch,
}: SearchProps & { onNew: () => void; onRefresh: () => void; onExport: () => void; onPrint: () => void; canExport: boolean }) {
  return (
    <Toolbar ariaLabel="List actions" actions={[
      { id: "new", label: "New", icon: Plus, onClick: onNew },
      { id: "refresh", label: "Refresh", icon: RefreshCw, onClick: onRefresh, separatorBefore: true },
      { id: "search", label: "Search", icon: Search, onClick: onToggleSearch, separatorBefore: true },
      { id: "export", label: "Export", icon: FileDown, onClick: onExport, disabled: !canExport, separatorBefore: true },
      { id: "print", label: "Print", icon: Printer, onClick: onPrint, disabled: !canExport },
    ]} trailing={
      <div className="erp-toolbar-meta">
        {searchOpen && <div className="erp-toolbar-search"><Input aria-label="Search records" value={searchTerm} onChange={(event) => onSearchChange(event.target.value)} placeholder="Search records…" /><Button type="button" variant="ghost" size="icon" aria-label="Close search" onClick={onCloseSearch}><X size={14}/></Button></div>}
      </div>
    } />
  );
}

export function KanbanToolbar({ onNew, onRefresh, onSearch, searchOpen, searchTerm, onSearchChange, onCloseSearch }: SearchProps & { onNew: () => void; onRefresh: () => void; onSearch: () => void }) {
  return (
    <Toolbar ariaLabel="Kanban actions" actions={[
      { id: "new-card", label: "New", icon: Plus, onClick: onNew },
      { id: "refresh-board", label: "Refresh", icon: RefreshCw, onClick: onRefresh, separatorBefore: true },
      { id: "search-board", label: "Search", icon: Search, onClick: onSearch, separatorBefore: true },
    ]} trailing={searchOpen ? <div className="erp-toolbar-search"><Input aria-label="Search cards" value={searchTerm} onChange={(event) => onSearchChange(event.target.value)} placeholder="Find cards…" /><Button type="button" variant="ghost" size="icon" aria-label="Close search" onClick={onCloseSearch}><X size={14}/></Button></div> : null} />
  );
}

export function ReportToolbar({ onRun, onExport, onPrint, canExport, running }: { onRun: () => void; onExport: () => void; onPrint: () => void; canExport: boolean; running: boolean }) {
  return <Toolbar ariaLabel="Report actions" actions={[
    { id: "run-report", label: running ? "Running…" : "Run", icon: Play, onClick: onRun, disabled: running },
    { id: "export-report", label: "Export", icon: FileDown, onClick: onExport, disabled: !canExport, separatorBefore: true },
    { id: "print-report", label: "Print", icon: Printer, onClick: onPrint, disabled: !canExport },
  ]} />;
}

export function FormToolbar({
  onSave,
  onCancel,
  onReset,
  saving,
  canSave,
}: {
  onSave: () => void;
  onCancel: () => void;
  onReset: () => void;
  saving: boolean;
  canSave: boolean;
}) {
  return <Toolbar ariaLabel="Document actions" actions={[
    { id: "save-document", label: saving ? "Saving…" : "Save", icon: Check, onClick: onSave, disabled: saving || !canSave },
    { id: "reset-document", label: "Reset", icon: RotateCcw, onClick: onReset, separatorBefore: true },
    { id: "cancel-document", label: "Cancel", icon: X, onClick: onCancel, separatorBefore: true },
  ]} />;
}
