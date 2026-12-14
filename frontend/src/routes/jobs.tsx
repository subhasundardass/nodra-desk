import { useMemo, useRef, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { createColumnHelper } from "@tanstack/react-table";
import { Plus, RefreshCw } from "lucide-react";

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

function JobsPage() {
  const [name, setName] = useState("");
  const nameInputRef = useRef<HTMLInputElement>(null);
  const queryClient = useQueryClient();

  const jobs = useQuery({ queryKey: ["jobs"], queryFn: listJobs });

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
            label: "New job",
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
        ]}
        trailing={<span className="count-label">{jobs.data?.length ?? "—"} jobs</span>}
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
            data={jobs.data ?? []}
            getRowId={(job) => String(job.id)}
            emptyMessage="No jobs have been created yet."
          />
        )}
      </section>
    </div>
  );
}
