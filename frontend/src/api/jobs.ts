import { apiRequest, desktopService, platformRequest, readJSON, readVoid, sessionToken } from "./client";

export type BackgroundJob = {
  id: string;
  name: string;
  queue: string;
  status: "queued" | "running" | "succeeded" | "failed" | "cancelled";
  payload: Record<string, unknown>;
  result?: Record<string, unknown>;
  last_error?: string;
  priority: number;
  attempts: number;
  max_attempts: number;
  timeout: number;
  run_at: string;
  created_at: string;
  updated_at: string;
  started_at?: string;
  finished_at?: string;
};

export type BackgroundJobOptions = {
  name: string;
  payload?: Record<string, unknown>;
  queue?: string;
  priority?: number;
  run_at?: string;
  max_attempts?: number;
  timeout_seconds?: number;
};

export type BackgroundScheduleOptions = Omit<BackgroundJobOptions, "run_at"> & {
  interval_seconds: number;
};

export type BackgroundJobListOptions = {
  limit?: number;
  offset?: number;
  status?: BackgroundJob["status"] | "";
};

function query(options: BackgroundJobListOptions): string {
  const params = new URLSearchParams();
  if (options.limit !== undefined) params.set("limit", String(options.limit));
  if (options.offset !== undefined) params.set("offset", String(options.offset));
  if (options.status) params.set("status", options.status);
  const value = params.toString();
  return value ? "?" + value : "";
}

export function listBackgroundJobs(options: BackgroundJobListOptions = {}): Promise<BackgroundJob[]> {
  return platformRequest(
    async () => (await desktopService()).ListBackgroundJobs(sessionToken(), options.limit ?? 0, options.offset ?? 0, options.status ?? ""),
    async () => readJSON<BackgroundJob[]>(await apiRequest("/api/v1/background-jobs" + query(options)), "Could not load background jobs."),
  );
}

export function enqueueBackgroundJob(options: BackgroundJobOptions): Promise<BackgroundJob> {
  const request = {
    name: options.name, payload: options.payload ?? {}, queue: options.queue ?? "",
    priority: options.priority ?? 0, ...(options.run_at ? { run_at: options.run_at } : {}),
    max_attempts: options.max_attempts ?? 0, timeout_seconds: options.timeout_seconds ?? 0,
  };
  return platformRequest(
    async () => (await desktopService()).EnqueueBackgroundJob(sessionToken(), request),
    async () => readJSON<BackgroundJob>(await apiRequest("/api/v1/background-jobs", { method: "POST", body: JSON.stringify(request) }), "Could not enqueue background job."),
  );
}

export function getBackgroundJob(id: string): Promise<BackgroundJob> {
  return platformRequest(
    async () => (await desktopService()).GetBackgroundJob(sessionToken(), id),
    async () => readJSON<BackgroundJob>(await apiRequest("/api/v1/background-jobs/" + encodeURIComponent(id)), "Could not load background job."),
  );
}

export function cancelBackgroundJob(id: string): Promise<void> {
  return platformRequest(
    async () => { await (await desktopService()).CancelBackgroundJob(sessionToken(), id); },
    async () => readVoid(await apiRequest("/api/v1/background-jobs/" + encodeURIComponent(id) + "/cancel", { method: "POST" }), "Could not cancel background job."),
  );
}

export function createBackgroundSchedule(options: BackgroundScheduleOptions): Promise<string> {
  const request = {
    name: options.name, payload: options.payload ?? {}, queue: options.queue ?? "",
    priority: options.priority ?? 0, interval_seconds: options.interval_seconds,
    max_attempts: options.max_attempts ?? 0, timeout_seconds: options.timeout_seconds ?? 0,
  };
  return platformRequest(
    async () => (await desktopService()).CreateBackgroundSchedule(sessionToken(), request),
    async () => {
      const result = await readJSON<{ id: string }>(await apiRequest("/api/v1/background-schedules", { method: "POST", body: JSON.stringify(request) }), "Could not create background schedule.");
      return result.id;
    },
  );
}

export function cancelBackgroundSchedule(id: string): Promise<void> {
  return platformRequest(
    async () => { await (await desktopService()).CancelBackgroundSchedule(sessionToken(), id); },
    async () => readVoid(await apiRequest("/api/v1/background-schedules/" + encodeURIComponent(id), { method: "DELETE" }), "Could not cancel background schedule."),
  );
}
