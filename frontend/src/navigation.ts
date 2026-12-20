import { BriefcaseBusiness, FileInput, FileText, House, Database, Layers3, type LucideIcon } from "lucide-react";

export type AppRoute = "/" | "/form-components" | "/form" | "/doctype-form" | "/resources" | "/doctype-manager" | "/doctype-detail";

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
      { id: "doctype-manager", label: "DocType Manager", icon: Layers3, to: "/doctype-manager" },
      { id: "resources", label: "Resources", icon: Database, to: "/resources" },
      { id: "doctype-form", label: "DocType form", icon: FileText, to: "/doctype-form" },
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
