import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { createJob, listJobs } from "../api";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";

export const Route = createFileRoute("/jobs")({
  component: JobsPage,
});

function JobsPage() {
  const [name, setName] = useState("");
  const queryClient = useQueryClient();

  const jobs = useQuery({
    queryKey: ["jobs"],
    queryFn: listJobs,
  });

  const create = useMutation({
    mutationFn: createJob,
    onSuccess: () => {
      setName("");
      void queryClient.invalidateQueries({ queryKey: ["jobs"] });
    },
  });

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

      <section className="content-panel">
        <div className="panel-heading">
          <div>
            <h2>Create a job</h2>
            <p>Give the background task a name to add it to the queue.</p>
          </div>
        </div>

        <form className="job-form" onSubmit={submit}>
          <label className="visually-hidden" htmlFor="job-name">
            Job name
          </label>
          <Input
            id="job-name"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="Enter a job name"
          />
          <Button
            variant={"destructive"}
            type="submit"
            disabled={!name.trim() || create.isPending}
          >
            {create.isPending ? "Creating…" : "Create job"}
          </Button>
        </form>
        {create.isError && (
          <p className="inline-error" role="alert">
            {create.error.message}
          </p>
        )}
      </section>

      <section className="content-panel">
        <div className="panel-heading panel-heading-row">
          <div>
            <h2>Recent jobs</h2>
            <p>Background jobs submitted to this workspace.</p>
          </div>
          <span className="count-label">{jobs.data?.length ?? "—"} jobs</span>
        </div>

        {jobs.isLoading ? (
          <p className="empty-state">Loading jobs…</p>
        ) : jobs.isError ? (
          <p className="empty-state inline-error" role="alert">
            {jobs.error.message}
          </p>
        ) : jobs.data?.length ? (
          <div className="job-list">
            {jobs.data.map((job) => (
              <article className="job-row" key={job.id}>
                <span className="job-row-icon" aria-hidden="true">
                  ⌁
                </span>
                <span className="job-row-copy">
                  <strong>{job.name}</strong>
                  <small>
                    Created {new Date(job.created_at).toLocaleString()}
                  </small>
                </span>
                <span
                  className={`job-status status-${job.status.toLowerCase()}`}
                >
                  {job.status}
                </span>
              </article>
            ))}
          </div>
        ) : (
          <p className="empty-state">No jobs have been created yet.</p>
        )}
      </section>
    </div>
  );
}
