import * as DesktopService from "../bindings/github.com/incurl/nodra-desk/internal/transport/desktop/service.js";

export type Job = {
  id: number;
  name: string;
  status: string;
  input: Record<string, unknown>;
  created_at: string;
};
declare global {
  interface Window {
    NodraDesk?: { apiBase?: string };
  }
}
const desktop = () =>
  window.location.protocol === "wails:" ||
  window.location.hostname === "wails.localhost" ||
  window.location.hostname.endsWith(".wails.localhost");
const apiBase = window.NodraDesk?.apiBase ?? "";
export async function listJobs(): Promise<Job[]> {
  if (desktop()) return DesktopService.GetJobs(50, 0);
  const response = await fetch(`${apiBase}/api/v1/jobs`);
  if (!response.ok) throw new Error("Could not load jobs");
  return response.json();
}
export async function createJob(name: string): Promise<Job> {
  if (desktop()) return DesktopService.CreateJob(name, {});
  const response = await fetch(`${apiBase}/api/v1/jobs`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, input: {} }),
  });
  if (!response.ok) throw new Error("Could not create job");
  return response.json();
}
export async function cancelJob(id: number): Promise<void> {
  if (desktop()) return DesktopService.CancelJob(id);
  const response = await fetch(`${apiBase}/api/v1/jobs/${id}/cancel`, {
    method: "POST",
  });
  if (!response.ok) throw new Error("Could not cancel job");
}
