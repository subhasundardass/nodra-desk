import { createFileRoute } from "@tanstack/react-router";
import { ResourcesPage } from "../system/pages/resources";

export const Route = createFileRoute("/resources")({
  component: ResourcesPage,
});
