import { BriefcaseBusiness, ChartNoAxesCombined, ClipboardList, FileInput, FileText, House, Layers3, ShieldCheck, Workflow, type LucideIcon } from "lucide-react";

export type AppRoute = "/" | "/jobs" | "/form-components" | "/form" | "/role-permissions" | "/workflow-permissions" | "/reports";

export interface NavigationDefinition {
  id: string;
  label: string;
  icon: LucideIcon;
  to?: AppRoute;
  children?: NavigationDefinition[];
}

export const navigationDefinition: NavigationDefinition[] = [
  {
    id: "workspace",
    label: "Workspace",
    icon: BriefcaseBusiness,
    children: [
      { id: "overview", label: "Overview", icon: House, to: "/" },
      { id: "form-components", label: "Form components", icon: FileInput, to: "/form-components" },
      { id: "document-form", label: "Form", icon: FileText, to: "/form" },
    ],
  },
  {
    id: "security",
    label: "Security",
    icon: ShieldCheck,
    children: [
      { id: "role-permissions", label: "Role permissions", icon: ShieldCheck, to: "/role-permissions" },
      { id: "workflow-permissions", label: "Workflow permissions", icon: Workflow, to: "/workflow-permissions" },
    ],
  },
  {
    id: "operations",
    label: "Operations",
    icon: ClipboardList,
    children: [
      { id: "background-jobs", label: "Background jobs", icon: Layers3, to: "/jobs" },
      { id: "reports", label: "Reports", icon: ChartNoAxesCombined, to: "/reports" },
    ],
  },
];

export function findActiveNavigation(pathname: string): NavigationDefinition | undefined {
  function find(items: NavigationDefinition[]): NavigationDefinition | undefined {
    for (const item of items) {
      if (item.to && (pathname === item.to || (item.to !== "/" && pathname.startsWith(`${item.to}/`)))) {
        return item;
      }
      const child = item.children ? find(item.children) : undefined;
      if (child) return child;
    }
    return undefined;
  }

  return find(navigationDefinition);
}
