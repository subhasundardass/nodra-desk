import { useEffect, useState } from "react";
import { LogOut, PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { getCurrentSession, signIn, signOut, type AuthUser } from "../auth";
import { LoginPage } from "../components/auth/login-page";
import { WorkspaceTabs, type WorkspaceTab } from "../components/layout/workspace-tabs";
import { AppFooter } from "../components/layout/app-footer";
import {
  createRootRoute,
  Link,
  Outlet,
  useRouterState,
  useNavigate,
} from "@tanstack/react-router";

import { TreeMenu, type TreeMenuItem } from "../components/ui/tree-menu";
import { findActiveNavigation, navigationDefinition, type AppRoute } from "../navigation";

import "../style.css";
import "../workspace-responsive.css";

export const Route = createRootRoute({
  component: RootComponent,
});

function RootComponent() {
  const [authUser, setAuthUser] = useState<AuthUser | null>(null);
  const [authReady, setAuthReady] = useState(false);

  useEffect(() => {
    let active = true;
    getCurrentSession().then((user) => {
      if (active) setAuthUser(user);
    }).finally(() => {
      if (active) setAuthReady(true);
    });
    return () => { active = false; };
  }, []);

  async function handleLogin(email: string, password: string) {
    const user = await signIn(email, password);
    setAuthUser(user);
    return user;
  }

  async function handleLogout() {
    try {
      await signOut();
    } finally {
      setAuthUser(null);
      setTabs([]);
    }
  }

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
  const activeRoute: AppRoute | null = pathname === "/" || pathname === "/jobs" || pathname === "/form-components" || pathname === "/form" || pathname === "/role-permissions" || pathname === "/workflow-permissions" || pathname === "/reports" ? pathname : null;
  const [tabs, setTabs] = useState<WorkspaceTab[]>([]);

  useEffect(() => {
    if (!activeRoute) return;
    setTabs((current) => {
      const existing = current.find((tab) => tab.to === activeRoute);
      if (existing) return current;
      return [...current, { id: activeRoute, to: activeRoute, title: currentPage }];
    });
  }, [activeRoute, currentPage]);

  function closeTab(tabId: string) {
    const index = tabs.findIndex((tab) => tab.id === tabId);
    if (index < 0 || tabs.length <= 1) return;
    const closingActive = tabs[index]?.to === activeRoute;
    const nextTabs = tabs.filter((tab) => tab.id !== tabId);
    setTabs(nextTabs);
    if (closingActive) {
      const nextTab = nextTabs[Math.max(0, index - 1)] ?? nextTabs[0];
      if (nextTab) void navigate({ to: nextTab.to });
    }
  }
  const selectedId = activeNavigation?.id;
  const navigationItems: TreeMenuItem[] = navigationDefinition.map((section) => ({
    ...section,
    children: section.children?.map((item) => {
      const destination = item.to;
      return {
        ...item,
        onSelect: destination
          ? () => void navigate({ to: destination })
          : undefined,
      };
    }),
  }));

  if (!authReady) {
    return <main className="grid min-h-screen place-items-center bg-slate-100 text-sm text-slate-500">Loading your workspace…</main>;
  }
  if (!authUser) return <LoginPage onLogin={handleLogin} />;

  return (
    <div className={`app-shell${sidebarCollapsed ? " sidebar-collapsed" : ""}`}>
          <aside className="sidebar">
            <Link to="/" className="brand" aria-label="Nodra Desk home">
              <span className="brand-mark">N</span>
              <span className="brand-copy">
                <strong>Nodra Desk</strong>
                <small>Business workspace</small>
              </span>
            </Link>

            <TreeMenu items={navigationItems} selectedId={selectedId} defaultExpandedIds={["workspace", "operations", "security"]} ariaLabel="Application navigation" />

            <div className="sidebar-bottom">
              <div className="workspace-card">
                <span className="workspace-avatar">ND</span>
                <span className="workspace-copy">
                  <strong>Local workspace</strong>
                  <small>Personal environment</small>
                </span>
                <span className="workspace-state" aria-label="Local" />
              </div>
              {/* <p className="sidebar-version">NODRA DESK · DEVELOPMENT</p> */}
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
              <div className="ml-auto flex shrink-0 items-center gap-3">
                <div className="flex min-w-0 items-center gap-2 text-xs text-slate-600" title={authUser.email}>
                  <span className="grid size-7 shrink-0 place-items-center rounded-full bg-blue-100 text-[11px] font-semibold text-blue-800">{authUser.email.slice(0, 1).toUpperCase()}</span>
                  <span className="max-w-48 truncate">{authUser.email}</span>
                </div>
                <button type="button" onClick={() => void handleLogout()} title="Sign out" aria-label="Sign out"
                  className="grid size-7 shrink-0 place-items-center rounded-md text-slate-500 hover:bg-slate-200 hover:text-slate-900">
                  <LogOut size={15} />
                </button>
              </div>
            </header>

            <WorkspaceTabs
              tabs={tabs}
              activePath={activeRoute}
              onSelect={(tab) => void navigate({ to: tab.to })}
              onClose={closeTab}
            />
            <main className="page-content">
              <Outlet />
            </main>

            <AppFooter />
          </div>
    </div>
  );
}

