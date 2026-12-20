import { BriefcaseBusiness, ClipboardList, FileInput, FileText, House, Layers3, Database, type LucideIcon } from "lucide-react";

export type AppRoute = "/" | "/jobs" | "/form-components" | "/form" | "/doctype-form" | "/resources";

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
      { id: "resources", label: "Resources", icon: Database, to: "/resources" },
      { id: "doctype-form", label: "DocType form", icon: FileText, to: "/doctype-form" },
    ],
  },
  {
    id: "operations",
    label: "Operations",
    icon: ClipboardList,
    children: [
      { id: "background-jobs", label: "Background jobs", icon: Layers3, to: "/jobs" },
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
