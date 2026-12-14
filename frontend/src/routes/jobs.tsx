import { useMemo, useRef, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { createColumnHelper } from "@tanstack/react-table";
import { Check, FileDown, Play, Plus, Printer, RefreshCw, RotateCcw, Search, X, ChartNoAxesCombined, Columns3, FilePenLine, List } from "lucide-react";

import { createJob, listJobs, type Job } from "../api";
import { Badge } from "../components/ui/badge";
import { DataTable } from "../components/ui/data-table";
import { FormField } from "../components/ui/form-field";
import { Input } from "../components/ui/input";
import {
  DocumentFormView,
  WorkspaceHeader,
  WorkspaceSection,
  WorkspaceViewSwitcher,
  type WorkspaceView,
} from "../components/ui/workspace";
import { Toolbar, type ToolbarAction } from "../components/ui/toolbar";
import { Button } from "../components/ui/button";

export const Route = createFileRoute("/jobs")({ component: JobsPage });
const column = createColumnHelper<Job>();
const viewOptions = [
  { id: "list", label: "List", icon: List },
  { id: "form", label: "Form", icon: FilePenLine },
  { id: "kanban", label: "Kanban", icon: Columns3 },
  { id: "report", label: "Report", icon: ChartNoAxesCombined },
] as const;

function statusVariant(status: string) {
  switch (status.toLowerCase()) {
    case "completed":
    case "success":
      return "success" as const;
    case "pending":
    case "queued":
    case "running":
      return "warning" as const;
    case "failed":
    case "cancelled":
      return "danger" as const;
    default:
      return "secondary" as const;
  }
}

function downloadJobsCsv(jobs: Job[]) {
  const quote = (value: unknown) =>
    `"${String(value ?? "").replace(/"/g, '""')}"`;
  const rows = [
    ["ID", "Job name", "Status", "Created"],
    ...jobs.map((job) => [
      job.id,
      job.name,
      job.status,
      new Date(job.created_at).toLocaleString(),
    ]),
  ];
  const csv = rows.map((row) => row.map(quote).join(",")).join("\r\n");
  const url = URL.createObjectURL(
    new Blob(["\uFEFF", csv], { type: "text/csv;charset=utf-8" }),
  );
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = "background-jobs.csv";
  anchor.click();
  URL.revokeObjectURL(url);
}

function JobsPage() {
  const [name, setName] = useState("");
  const [view, setView] = useState<WorkspaceView>("list");
  const [createOpen, setCreateOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchTerm, setSearchTerm] = useState("");
  const nameInputRef = useRef<HTMLInputElement>(null);
  const queryClient = useQueryClient();
  const jobs = useQuery({ queryKey: ["jobs"], queryFn: listJobs });

  const visibleJobs = useMemo(() => {
    const term = searchTerm.trim().toLowerCase();
    return (jobs.data ?? []).filter(
      (job) =>
        !term ||
        [job.id, job.name, job.status].some((value) =>
          String(value).toLowerCase().includes(term),
        ),
    );
  }, [jobs.data, searchTerm]);

  const create = useMutation({
    mutationFn: createJob,
    onSuccess: () => {
      setName("");
      setCreateOpen(false);
      setView("list");
      void queryClient.invalidateQueries({ queryKey: ["jobs"] });
    },
  });

  const columns = useMemo(
    () => [
      column.accessor("id", { header: "ID", size: 78 }),
      column.accessor("name", {
        header: "Job name",
        cell: (info) => (
          <span className="font-semibold">{info.getValue()}</span>
        ),
      }),
      column.accessor("status", {
        header: "Status",
        cell: (info) => (
          <Badge variant={statusVariant(info.getValue())}>
            {info.getValue()}
          </Badge>
        ),
      }),
      column.accessor("created_at", {
        header: "Created",
        cell: (info) => new Date(info.getValue()).toLocaleString(),
      }),
    ],
    [],
  );

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (name.trim()) create.mutate(name.trim());
  }
  function openCreate() {
    setName("");
    setCreateOpen(true);
    setView("form");
    window.setTimeout(() => nameInputRef.current?.focus(), 0);
  }
  function closeForm() {
    setCreateOpen(false);
    setName("");
    setView("list");
  }
  function saveForm() {
    if (name.trim() && !create.isPending) create.mutate(name.trim());
  }
  function toggleSearch() {
    setSearchOpen((open) => !open);
    if (searchOpen) setSearchTerm("");
  }
  function closeSearch() {
    setSearchOpen(false);
    setSearchTerm("");
  }
  function exportVisible() {
    downloadJobsCsv(visibleJobs);
  }

  const counts = useMemo(() => {
    const all = visibleJobs;
    return {
      total: all.length,
      running: all.filter((job) =>
        ["running", "pending", "queued"].includes(job.status.toLowerCase()),
      ).length,
      completed: all.filter((job) =>
        ["completed", "success"].includes(job.status.toLowerCase()),
      ).length,
      failed: all.filter((job) =>
        ["failed", "cancelled"].includes(job.status.toLowerCase()),
      ).length,
    };
  }, [visibleJobs]);

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="OPERATIONS / AUTOMATION"
        title={view === "form" ? "New background job" : "Background jobs"}
        description={
          view === "form"
            ? "Create a new task for the application runtime."
            : "Monitor, create and review tasks handled by the application runtime."
        }
        actions={
          <Toolbar
            leading={
              view !== "form" ? (
                <WorkspaceViewSwitcher
                  value={view}
                  options={[...viewOptions]}
                  onChange={setView}
                />
              ) : null
            }
            actions={[
              {
                id: "refresh",
                label: "Refresh",
                icon: RefreshCw,
                group: "common",
                onClick: () => void jobs.refetch(),
                enabled: view !== "form" && !jobs.isFetching,
              },
              {
                id: "search",
                label: "Search",
                icon: Search,
                group: "common",
                onClick: toggleSearch,
                enabled: view !== "form",
              },
              {
                id: "export",
                label: "Export",
                icon: FileDown,
                group: "common",
                onClick: exportVisible,
                enabled: view !== "form" && visibleJobs.length > 0,
              },
              {
                id: "print",
                label: "Print",
                icon: Printer,
                group: "common",
                onClick: () => window.print(),
                enabled: view !== "form" && visibleJobs.length > 0,
              },
              {
                id: "new",
                label: "New",
                icon: Plus,
                group: "view",
                onClick: openCreate,
                visible: view === "list" || view === "kanban",
              },
              {
                id: "run-report",
                label: jobs.isFetching ? "Running…" : "Run",
                icon: Play,
                group: "view",
                onClick: () => void jobs.refetch(),
                visible: view === "report",
                enabled: !jobs.isFetching,
              },
              {
                id: "save",
                label: create.isPending ? "Saving…" : "Save",
                icon: Check,
                group: "document",
                onClick: saveForm,
                visible: view === "form",
                enabled: !!name.trim() && !create.isPending,
              },
              {
                id: "reset",
                label: "Reset",
                icon: RotateCcw,
                group: "document",
                onClick: () => setName(""),
                visible: view === "form",
              },
              {
                id: "cancel",
                label: "Cancel",
                icon: X,
                group: "document",
                onClick: closeForm,
                visible: view === "form",
              },
            ] satisfies ToolbarAction[]}
            trailing={
              searchOpen && view !== "form" ? (
                <div className="erp-toolbar-search">
                  <Input
                    aria-label="Search records"
                    value={searchTerm}
                    onChange={(event) => setSearchTerm(event.target.value)}
                    placeholder="Search records…"
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    aria-label="Close search"
                    onClick={closeSearch}
                  >
                    <X size={14} />
                  </Button>
                </div>
              ) : null
            }
          />
        }
      />

      {createOpen && (
        <DocumentFormView
          title="New background job"
          subtitle="Enter the details for this background task."
          status="Draft"
        >
          <WorkspaceSection className="workspace-form-panel">
            <div className="workspace-panel-heading">
              <div>
                <h2>Job details</h2>
                <p>Enter the task details before saving.</p>
              </div>
            </div>
            <form className="page-form" onSubmit={submit}>
              <FormField label="Job name" htmlFor="job-name">
                <Input
                  ref={nameInputRef}
                  id="job-name"
                  value={name}
                  onChange={(event) => setName(event.target.value)}
                  placeholder="Enter a job name"
                />
              </FormField>
              <button type="submit" className="sr-only" tabIndex={-1}>
                Save job
              </button>
            </form>
            {create.isError && (
              <p className="inline-error" role="alert">
                {create.error.message}
              </p>
            )}
          </WorkspaceSection>
        </DocumentFormView>
      )}

      {view !== "form" && (
        <WorkspaceSection className="workspace-data-section">
          <div className="workspace-data-heading">
            <div>
              <h2>
                {view === "list"
                  ? "All jobs"
                  : view === "kanban"
                    ? "Job board"
                    : "Job summary"}
              </h2>
              <p>
                {visibleJobs.length} records{" "}
                {searchTerm ? "matching your search" : "in this view"}
              </p>
            </div>
            <span className="workspace-refresh-state">
              {jobs.isFetching ? "Updating…" : "Up to date"}
            </span>
          </div>
          {jobs.isLoading ? (
            <p className="empty-state">Loading jobs…</p>
          ) : jobs.isError ? (
            <p className="empty-state inline-error" role="alert">
              {jobs.error.message}
            </p>
          ) : view === "list" ? (
            <DataTable
              columns={columns}
              data={visibleJobs}
              getRowId={(job) => String(job.id)}
              emptyMessage={
                searchTerm
                  ? "No jobs match your search."
                  : "No jobs have been created yet."
              }
            />
          ) : view === "kanban" ? (
            <div className="job-kanban">
              {(["Pending", "Running", "Completed", "Failed"] as const).map(
                (status) => {
                  const group = visibleJobs.filter((job) => {
                    const value = job.status.toLowerCase();
                    if (status === "Pending")
                      return ["pending", "queued"].includes(value);
                    if (status === "Completed")
                      return ["completed", "success"].includes(value);
                    if (status === "Failed")
                      return ["failed", "cancelled"].includes(value);
                    return value === "running";
                  });
                  return (
                    <section className="job-kanban-column" key={status}>
                      <header>
                        <strong>{status}</strong>
                        <span>{group.length}</span>
                      </header>
                      {group.length ? (
                        group.map((job) => (
                          <article className="job-kanban-card" key={job.id}>
                            <strong>{job.name}</strong>
                            <small>#{job.id}</small>
                            <Badge variant={statusVariant(job.status)}>
                              {job.status}
                            </Badge>
                          </article>
                        ))
                      ) : (
                        <p className="kanban-empty">No jobs</p>
                      )}
                    </section>
                  );
                },
              )}
            </div>
          ) : (
            <div className="job-report">
              <div className="job-report-metrics">
                <article>
                  <span>Total jobs</span>
                  <strong>{counts.total}</strong>
                </article>
                <article>
                  <span>Active / queued</span>
                  <strong>{counts.running}</strong>
                </article>
                <article>
                  <span>Completed</span>
                  <strong>{counts.completed}</strong>
                </article>
                <article>
                  <span>Failed / cancelled</span>
                  <strong>{counts.failed}</strong>
                </article>
              </div>
              <h3>Status breakdown</h3>
              <div className="job-report-table">
                {(["Pending", "Running", "Completed", "Failed"] as const).map(
                  (status) => {
                    const count = visibleJobs.filter((job) => {
                      const value = job.status.toLowerCase();
                      if (status === "Pending")
                        return ["pending", "queued"].includes(value);
                      if (status === "Completed")
                        return ["completed", "success"].includes(value);
                      if (status === "Failed")
                        return ["failed", "cancelled"].includes(value);
                      return value === "running";
                    }).length;
                    return (
                      <div key={status}>
                        <span>{status}</span>
                        <strong>{count}</strong>
                        <span className="report-bar">
                          <i
                            style={{
                              width: `${visibleJobs.length ? (count / visibleJobs.length) * 100 : 0}%`,
                            }}
                          />
                        </span>
                      </div>
                    );
                  },
                )}
              </div>
            </div>
          )}
        </WorkspaceSection>
      )}
      <div
        className="workspace-status-line"
        style={{ display: view === "form" ? "none" : undefined }}
      >
        <span>
          {visibleJobs.length} of {jobs.data?.length ?? 0} jobs
        </span>
        <span>Background jobs · {view.toUpperCase()} VIEW</span>
      </div>
    </div>
  );
}
