import { nodra } from "./nodra";

export type BackgroundJob = {
  id: string;
  name: string;
  queue: string;
  status: string;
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
  started_at?: string | null;
  finished_at?: string | null;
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

export function listBackgroundJobs(options: BackgroundJobListOptions = {}): Promise<BackgroundJob[]> {
  return nodra.call<BackgroundJob[]>("BackgroundJob", "list", {
    limit: options.limit ?? 0,
    offset: options.offset ?? 0,
    status: options.status ?? "",
  });
}

export function enqueueBackgroundJob(options: BackgroundJobOptions): Promise<BackgroundJob> {
  return nodra.call<BackgroundJob>("BackgroundJob", "enqueue", {
    name: options.name,
    payload: options.payload ?? {},
    queue: options.queue ?? "",
    priority: options.priority ?? 0,
    run_at: options.run_at ?? "0001-01-01T00:00:00Z",
    max_attempts: options.max_attempts ?? 0,
    timeout_seconds: options.timeout_seconds ?? 0,
  });
}

export function getBackgroundJob(id: string): Promise<BackgroundJob> {
  return nodra.call<BackgroundJob>("BackgroundJob", "get", { id });
}

export function cancelBackgroundJob(id: string): Promise<void> {
  return nodra.call<void>("BackgroundJob", "cancel", { id });
}

export function createBackgroundSchedule(options: BackgroundScheduleOptions): Promise<string> {
  return nodra.call<string>("BackgroundJob", "schedule_every", {
    name: options.name,
    payload: options.payload ?? {},
    queue: options.queue ?? "",
    priority: options.priority ?? 0,
    interval_seconds: options.interval_seconds,
    max_attempts: options.max_attempts ?? 0,
    timeout_seconds: options.timeout_seconds ?? 0,
  });
}

export function cancelBackgroundSchedule(id: string): Promise<void> {
  return nodra.call<void>("BackgroundJob", "cancel_schedule", { id });
}
