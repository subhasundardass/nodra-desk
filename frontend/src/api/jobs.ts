import { apiRequest, desktopService, isDesktop, readJSON, readVoid } from "./client";
import type { Job } from "./types";

export async function listJobs(): Promise<Job[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetJobs(50, 0);
  }

  return readJSON(await apiRequest("/api/v1/jobs"), "Could not load jobs");
}

export async function createJob(name: string): Promise<Job> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.CreateJob(name, {});
  }

  return readJSON(await apiRequest("/api/v1/jobs", {
    method: "POST",
    auth: false,
    body: JSON.stringify({ name, input: {} }),
  }), "Could not create job");
}

export async function cancelJob(id: number): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.CancelJob(id);
    return;
  }

  await readVoid(await apiRequest(`/api/v1/jobs/${id}/cancel`, {
    method: "POST",
  }), "Could not cancel job");
}
