import { useMemo, useRef, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { createColumnHelper } from "@tanstack/react-table";
import { FileDown, Plus, Printer, RefreshCw, Search, X } from "lucide-react";

import { createJob, listJobs, type Job } from "../api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { DataTable } from "../components/ui/data-table";
import { FormField } from "../components/ui/form-field";
import { Input } from "../components/ui/input";
import { Toolbar } from "../components/ui/toolbar";

export const Route = createFileRoute("/jobs")({
  component: JobsPage,
});

const column = createColumnHelper<Job>();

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
  const quote = (value: unknown) => `"${String(value ?? "").replace(/"/g, '""')}"`;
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
  const url = URL.createObjectURL(new Blob(["\uFEFF", csv], { type: "text/csv;charset=utf-8" }));
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = "background-jobs.csv";
  anchor.click();
  URL.revokeObjectURL(url);
}

function JobsPage() {
  const [name, setName] = useState("");
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchTerm, setSearchTerm] = useState("");
  const nameInputRef = useRef<HTMLInputElement>(null);
  const queryClient = useQueryClient();

  const jobs = useQuery({ queryKey: ["jobs"], queryFn: listJobs });
  const visibleJobs = useMemo(() => {
    const term = searchTerm.trim().toLowerCase();
    if (!term) return jobs.data ?? [];
    return (jobs.data ?? []).filter((job) =>
      [job.id, job.name, job.status].some((value) =>
        String(value).toLowerCase().includes(term),
      ),
    );
  }, [jobs.data, searchTerm]);

  const create = useMutation({
    mutationFn: createJob,
    onSuccess: () => {
      setName("");
      void queryClient.invalidateQueries({ queryKey: ["jobs"] });
    },
  });

  const columns = useMemo(
    () => [
      column.accessor("id", {
        header: "ID",
        size: 72,
      }),
      column.accessor("name", {
        header: "Job name",
        cell: (info) => <span className="font-semibold">{info.getValue()}</span>,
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

  return (
    <div className="page-stack">
      <section className="page-heading">
        <div>
          <p className="eyebrow">OPERATIONS</p>
          <h1>Background jobs</h1>
          <p className="page-description">
            Create and track work handled by the application runtime.
          </p>
        </div>
      </section>

      <Toolbar
        ariaLabel="Background jobs actions"
        actions={[
          {
            id: "new-job",
            label: "New",
            icon: Plus,
            onClick: () => nameInputRef.current?.focus(),
          },
          {
            id: "refresh-jobs",
            label: "Refresh",
            icon: RefreshCw,
            onClick: () => void jobs.refetch(),
            disabled: jobs.isFetching,
            separatorBefore: true,
          },
          {
            id: "search-jobs",
            label: "Search",
            icon: Search,
            onClick: () => {
              setSearchOpen((open) => !open);
              if (searchOpen) setSearchTerm("");
            },
            separatorBefore: true,
          },
          {
            id: "export-jobs",
            label: "Export",
            icon: FileDown,
            onClick: () => downloadJobsCsv(visibleJobs),
            disabled: visibleJobs.length === 0,
            separatorBefore: true,
          },
          {
            id: "print-jobs",
            label: "Print",
            icon: Printer,
            onClick: () => window.print(),
            disabled: visibleJobs.length === 0,
          },
        ]}
        trailing={
          <div className="erp-toolbar-meta">
            {searchOpen && (
              <div className="erp-toolbar-search">
                <Input
                  aria-label="Search jobs"
                  value={searchTerm}
                  onChange={(event) => setSearchTerm(event.target.value)}
                  placeholder="Find jobs…"
                />
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label="Close search"
                  onClick={() => {
                    setSearchOpen(false);
                    setSearchTerm("");
                  }}
                >
                  <X size={14} />
                </Button>
              </div>
            )}
            <span className="count-label">{visibleJobs.length} / {jobs.data?.length ?? "—"} jobs</span>
          </div>
        }
      />

      <section className="content-panel">
        <div className="panel-heading">
          <div>
            <h2>Create a job</h2>
            <p>Give the background task a name to add it to the queue.</p>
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
          <Button type="submit" variant="default" disabled={!name.trim() || create.isPending}>
            {create.isPending ? "Creating…" : "Create job"}
          </Button>
        </form>
        {create.isError && (
          <p className="inline-error" role="alert">{create.error.message}</p>
        )}
      </section>

      <section className="content-panel">
        <div className="panel-heading panel-heading-row">
          <div>
            <h2>Recent jobs</h2>
            <p>Background jobs submitted to this workspace.</p>
          </div>
        </div>

        {jobs.isLoading ? (
          <p className="empty-state">Loading jobs…</p>
        ) : jobs.isError ? (
          <p className="empty-state inline-error" role="alert">{jobs.error.message}</p>
        ) : (
          <DataTable
            columns={columns}
            data={visibleJobs}
            getRowId={(job) => String(job.id)}
            emptyMessage={searchTerm ? "No jobs match your search." : "No jobs have been created yet."}
          />
        )}
      </section>
    </div>
  );
}
