import { useState, type ReactNode } from "react";
import {
  createRootRoute,
  HeadContent,
  Link,
  Outlet,
  Scripts,
  useRouterState,
} from "@tanstack/react-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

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
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const currentPage = pathname === "/jobs" ? "Background jobs" : "Overview";

  return (
    <RootDocument>
      <QueryClientProvider client={queryClient}>
        <div className="app-shell">
          <aside className="sidebar">
            <Link to="/" className="brand" aria-label="Nodra Desk home">
              <span className="brand-mark">N</span>
              <span className="brand-copy">
                <strong>Nodra Desk</strong>
                <small>Business workspace</small>
              </span>
            </Link>

            <div className="sidebar-section">
              <p className="sidebar-label">WORKSPACE</p>
              <nav className="primary-nav" aria-label="Main navigation">
                <Link
                  to="/"
                  activeOptions={{ exact: true }}
                  activeProps={{ className: "nav-link active" }}
                  inactiveProps={{ className: "nav-link" }}
                >
                  <span className="nav-symbol" aria-hidden="true">⌂</span>
                  <span>Overview</span>
                </Link>
              </nav>
            </div>

            <div className="sidebar-section">
              <p className="sidebar-label">OPERATIONS</p>
              <nav className="primary-nav" aria-label="Operations navigation">
                <Link
                  to="/jobs"
                  activeProps={{ className: "nav-link active" }}
                  inactiveProps={{ className: "nav-link" }}
                >
                  <span className="nav-symbol" aria-hidden="true">▤</span>
                  <span>Background jobs</span>
                </Link>
              </nav>
            </div>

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

            <footer className="app-footer" aria-label="Workspace status">
              <span className="footer-workspace"><span className="status-dot" /> Local workspace</span>
              <span>Development</span>
              <span className="footer-version">Nodra Desk</span>
            </footer>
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
