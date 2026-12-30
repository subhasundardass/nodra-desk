import { createFileRoute } from "@tanstack/react-router";
import { FormComponentsPage } from "../system/pages/form-components";

export const Route = createFileRoute("/form-components")({
  component: FormComponentsPage,
});
