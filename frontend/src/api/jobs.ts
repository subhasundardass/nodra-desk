import { apiRequest, desktopService, readJSON, readVoid } from "./client";
import type { Job } from "./types";

export async function listJobs(): Promise<Job[]> {
  if (typeof window !== "undefined" && (
    window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost")
  )) {
    const service = await desktopService();
    return service.GetJobs(50, 0);
  }

  return readJSON(await apiRequest("/api/v1/jobs"), "Could not load jobs");
}

export async function createJob(name: string): Promise<Job> {
  if (typeof window !== "undefined" && (
    window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost")
  )) {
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
  if (typeof window !== "undefined" && (
    window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost")
  )) {
    const service = await desktopService();
    await service.CancelJob(id);
    return;
  }

  await readVoid(await apiRequest(`/api/v1/jobs/${id}/cancel`, {
    method: "POST",
  }), "Could not cancel job");
}
