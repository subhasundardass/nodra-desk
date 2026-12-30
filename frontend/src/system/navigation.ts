import {
  Activity,
  BriefcaseBusiness,
  Database,
  FileInput,
  FileText,
  Files,
  House,
  Layers3,
  ShieldCheck,
  Users,
} from "lucide-react";
import type { NavigationDefinition } from "../core/navigation/types";

/**
 * Screens that belong to Nodra Desk itself, not to an installed business
 * module. Keep this registry focused on workspace and administration.
 */
export const systemNavigation: NavigationDefinition[] = [
  {
    id: "workspace",
    label: "Workspace",
    icon: BriefcaseBusiness,
    children: [
      { id: "overview", label: "Overview", icon: House, to: "/" },
      { id: "documents", label: "Documents", icon: Files, to: "/documents" },
      { id: "resources", label: "Resources", icon: Database, to: "/resources" },
      {
        id: "doctype-manager",
        label: "DocType Manager",
        icon: Layers3,
        to: "/doctype-manager",
      },
      {
        id: "form-components",
        label: "Form components",
        icon: FileInput,
        to: "/form-components",
      },
      { id: "document-form", label: "Form", icon: FileText, to: "/form" },
    ],
  },
  {
    id: "administration",
    label: "Administration",
    icon: ShieldCheck,
    children: [
      { id: "admin-users", label: "Users", icon: Users, to: "/admin/users" },
      {
        id: "admin-roles",
        label: "Roles & permissions",
        icon: ShieldCheck,
        to: "/admin/roles",
      },
      { id: "admin-audit", label: "Audit log", icon: Activity, to: "/admin/audit" },
    ],
  },
];
