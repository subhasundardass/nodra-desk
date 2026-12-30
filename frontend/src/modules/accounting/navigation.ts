import { BookOpen, Calculator, LayoutDashboard, ReceiptText } from "lucide-react";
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
      {
        id: "accounting-chart-of-accounts",
        label: "Chart of Accounts",
        icon: BookOpen,
        to: "/accounting/chart-of-accounts",
      },
      {
        id: "accounting-receipt-entry",
        label: "Receipt Entry",
        icon: ReceiptText,
        to: "/accounting/receipt-entry",
      },
    ],
  },
];
