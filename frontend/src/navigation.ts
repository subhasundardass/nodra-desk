import { BriefcaseBusiness, FileInput, FileText, House, Database, Layers3, Files, Users, ShieldCheck, Activity, type LucideIcon } from "lucide-react";

export type AppRoute = "/" | "/form-components" | "/form" | "/doctype-form" | "/documents" | "/resources" | "/doctype-manager" | "/doctype-detail" | "/admin/users" | "/admin/roles" | "/admin/audit";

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
      { id: "documents", label: "Documents", icon: Files, to: "/documents" },
      { id: "resources", label: "Resources", icon: Database, to: "/resources" },
      { id: "doctype-manager", label: "DocType Manager", icon: Layers3, to: "/doctype-manager" },
      { id: "form-components", label: "Form components", icon: FileInput, to: "/form-components" },
      { id: "document-form", label: "Form", icon: FileText, to: "/form" },
    ],
  },
  {
    id: "administration",
    label: "Administration",
    icon: ShieldCheck,
    children: [
      { id: "admin-users", label: "Users", icon: Users, to: "/admin/users" },
      { id: "admin-roles", label: "Roles & permissions", icon: ShieldCheck, to: "/admin/roles" },
      { id: "admin-audit", label: "Audit log", icon: Activity, to: "/admin/audit" },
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
