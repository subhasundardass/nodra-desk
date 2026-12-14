import { useEffect, useState, type ReactNode } from "react";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { AppFooter } from "../components/layout/app-footer";
import {
  createRootRoute,
  HeadContent,
  Link,
  Outlet,
  Scripts,
  useRouterState,
  useNavigate,
} from "@tanstack/react-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import { TreeMenu, type TreeMenuItem } from "../components/ui/tree-menu";
import { findActiveNavigation, navigationDefinition } from "../navigation";

import "../style.css";

export const Route = createRootRoute({
  head: () => ({
    meta: [
      { charSet: "utf-8" },
      {
        name: "viewport",
        content: "width=device-width, initial-scale=1",
      },
      { title: "Nodra Desk" },
      {
        name: "description",
        content: "A workspace for metadata-driven business applications.",
      },
    ],
  }),
  component: RootComponent,
});

function RootComponent() {
  const [queryClient] = useState(() => new QueryClient());
  const [isCompactWindow, setIsCompactWindow] = useState(false);
  const [sidebarPreference, setSidebarPreference] = useState<boolean | null>(null);
  const sidebarCollapsed = sidebarPreference ?? isCompactWindow;

  useEffect(() => {
    const media = window.matchMedia("(max-width: 1100px)");
    const storedPreference = window.localStorage.getItem("nodra-desk.sidebar-collapsed");
    if (storedPreference === "true") setSidebarPreference(true);
    if (storedPreference === "false") setSidebarPreference(false);

    const updateCompactMode = () => {
      setIsCompactWindow(media.matches);
    };

    updateCompactMode();
    media.addEventListener("change", updateCompactMode);
    return () => media.removeEventListener("change", updateCompactMode);
  }, []);
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const navigate = useNavigate();
  const activeNavigation = findActiveNavigation(pathname);
  const currentPage = activeNavigation?.label ?? "Nodra Desk";
  const selectedId = activeNavigation?.id;
  const navigationItems: TreeMenuItem[] = navigationDefinition.map((section) => ({
    ...section,
    children: section.children?.map((item) => ({
      ...item,
      onSelect: item.to ? () => void navigate({ to: item.to }) : undefined,
    })),
  }));

  return (
    <RootDocument>
      <QueryClientProvider client={queryClient}>
        <div className={`app-shell${sidebarCollapsed ? " sidebar-collapsed" : ""}`}>
          <aside className="sidebar">
            <Link to="/" className="brand" aria-label="Nodra Desk home">
              <span className="brand-mark">N</span>
              <span className="brand-copy">
                <strong>Nodra Desk</strong>
                <small>Business workspace</small>
              </span>
            </Link>

            <TreeMenu items={navigationItems} selectedId={selectedId} defaultExpandedIds={["workspace", "operations"]} ariaLabel="Application navigation" />

            <div className="sidebar-bottom">
              <div className="workspace-card">
                <span className="workspace-avatar">ND</span>
                <span className="workspace-copy">
                  <strong>Local workspace</strong>
                  <small>Personal environment</small>
                </span>
                <span className="workspace-state" aria-label="Local" />
              </div>
              <p className="sidebar-version">NODRA DESK · DEVELOPMENT</p>
            </div>
          </aside>

          <div className="app-main">
            <header className="topbar">
              <button
                type="button"
                className="sidebar-toggle"
                onClick={() => {
                  const nextCollapsed = !sidebarCollapsed;
                  setSidebarPreference(nextCollapsed);
                  window.localStorage.setItem("nodra-desk.sidebar-collapsed", String(nextCollapsed));
                }}
                aria-label={sidebarCollapsed ? "Open navigation panel" : "Collapse navigation panel"}
                aria-expanded={!sidebarCollapsed}
                title={sidebarCollapsed ? "Open navigation panel" : "Collapse navigation panel"}
              >
                {sidebarCollapsed ? <PanelLeftOpen aria-hidden="true" /> : <PanelLeftClose aria-hidden="true" />}
              </button>
              <div className="topbar-context">
                <span className="topbar-product">Nodra Desk</span>
                <span className="topbar-divider">/</span>
                <span className="topbar-current">{currentPage}</span>
              </div>
              <div className="topbar-status">
                <span className="status-dot" />
                Local environment
              </div>
            </header>

            <main className="page-content">
              <Outlet />
            </main>

            <AppFooter />
          </div>
        </div>
      </QueryClientProvider>
    </RootDocument>
  );
}

function RootDocument({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="en">
      <head>
        <HeadContent />
      </head>
      <body>
        {children}
        <Scripts />
      </body>
    </html>
  );
}
