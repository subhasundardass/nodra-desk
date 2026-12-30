import { Calculator, LayoutDashboard } from "lucide-react";
import type { NavigationDefinition } from "../../core/navigation/types";

export const accountingNavigation: NavigationDefinition[] = [
  {
    id: "accounting",
    label: "Accounting",
    icon: Calculator,
    children: [
      {
        id: "accounting-dashboard",
        label: "Dashboard",
        icon: LayoutDashboard,
        to: "/accounting",
      },
    ],
  },
];
