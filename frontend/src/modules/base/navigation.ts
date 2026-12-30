import { Building2, LayoutDashboard } from "lucide-react";
import type { NavigationDefinition } from "../../core/navigation/types";

export const baseNavigation: NavigationDefinition[] = [
  {
    id: "base",
    label: "Base",
    icon: Building2,
    children: [
      {
        id: "base-dashboard",
        label: "Dashboard",
        icon: LayoutDashboard,
        to: "/base",
      },
      {
        id: "base-company",
        label: "Company",
        icon: Building2,
        to: "/base/company",
      },
    ],
  },
];
