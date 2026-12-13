import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { createJob, listJobs } from "../api";

export const Route = createFileRoute("/")({
  component: HomePage,
});

function HomePage() {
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
      void queryClient.invalidateQueries({
        queryKey: ["jobs"],
      });
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (name.trim()) {
      create.mutate(name.trim());
    }
  }

  return (
    <main>
      <header>
        <div className="mark">N</div>
        <div>
          <p className="eyebrow">NODRA-DESK WORKSPACE</p>
          <h1>Job control</h1>
        </div>
        <span className="live">
          <i /> READY
        </span>
      </header>

      <section className="intro">
        <p>OPERATIONS</p>
        <h2>Keep your work moving.</h2>
        <span>Create and track background jobs from one place.</span>
      </section>

      <form onSubmit={submit}>
        <input
          value={name}
          onChange={(event) => setName(event.target.value)}
          placeholder="Give your next job a name"
          aria-label="Job name"
        />
        <button disabled={create.isPending}>
          Create job <b>↗</b>
        </button>
      </form>

      {create.isError && <p className="error">{create.error.message}</p>}

      <section className="list">
        <div className="list-head">
          <div>
            <p className="eyebrow">YOUR QUEUE</p>
            <h3>Recent jobs</h3>
          </div>
          <span>{jobs.data?.length ?? "—"} jobs</span>
        </div>

        {jobs.isLoading ? (
          <p className="empty">Loading your queue…</p>
        ) : jobs.isError ? (
          <p className="empty error">{jobs.error.message}</p>
        ) : jobs.data?.length ? (
          jobs.data.map((job) => (
            <article key={job.id}>
              <div className="job-icon">⌘</div>

              <div className="job-title">
                <strong>{job.name}</strong>
                <small>
                  Created {new Date(job.created_at).toLocaleString()}
                </small>
              </div>

              <span className={`status ${job.status}`}>{job.status}</span>
            </article>
          ))
        ) : (
          <p className="empty">No jobs yet. Create one above to get started.</p>
        )}
      </section>

      <footer>
        NODRA-DESK
        <span>LOCAL FIRST · BUILT FOR THE LONG RUN</span>
      </footer>
    </main>
  );
}
