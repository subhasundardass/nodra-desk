import { useEffect, useState } from "react";
import { ChevronDown, LogOut, PanelLeftClose, PanelLeftOpen, ShieldCheck, UserRound } from "lucide-react";
import {
  WorkspaceTabs,
  type WorkspaceTab,
} from "../components/layout/workspace-tabs";
import { AppFooter } from "../components/layout/app-footer";
import { clearSession, readSession, saveSession } from "../auth/session";
import { getCurrentSession, logout } from "../api/auth";
import {
  createRootRoute,
  Link,
  Outlet,
  useRouterState,
  useNavigate,
} from "@tanstack/react-router";

import { TreeMenu, type TreeMenuItem } from "../components/ui/tree-menu";
import {
  findActiveNavigation,
  navigationDefinition,
  type AppRoute,
} from "../navigation";

import "../style.css";

export const Route = createRootRoute({
  component: RootComponent,
});

function RootComponent() {
  const [isCompactWindow, setIsCompactWindow] = useState(false);
  const [authReady, setAuthReady] = useState(false);
  const [sidebarPreference, setSidebarPreference] = useState<boolean | null>(
    null,
  );
  const sidebarCollapsed = sidebarPreference ?? isCompactWindow;

  useEffect(() => {
    const media = window.matchMedia("(max-width: 1100px)");
    const storedPreference = window.localStorage.getItem(
      "nodra-desk.sidebar-collapsed",
    );
    if (storedPreference === "true") setSidebarPreference(true);
    if (storedPreference === "false") setSidebarPreference(false);

    const updateCompactMode = () => setIsCompactWindow(media.matches);
    updateCompactMode();
    media.addEventListener("change", updateCompactMode);
    return () => media.removeEventListener("change", updateCompactMode);
  }, []);

  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });
  const routeSearch = useRouterState({
    select: (state) => state.location.search as Record<string, unknown>,
  });
  const selectedDocType =
    pathname === "/doctype-form" && typeof routeSearch.doctype === "string"
      ? routeSearch.doctype
      : undefined;
  const navigate = useNavigate();

  useEffect(() => {
    if (pathname === "/login") {
      setAuthReady(true);
      return;
    }
    const { token } = readSession();
    if (!token) {
      void navigate({ to: "/login", search: { redirect: pathname } });
      return;
    }
    let active = true;
    void getCurrentSession(token)
      .then((session) => {
        if (!active) return;
        saveSession(token, session.user, session.expires_at);
        setAuthReady(true);
      })
      .catch(() => {
        if (!active) return;
        clearSession();
        void navigate({ to: "/login", search: { redirect: pathname } });
      });
    return () => {
      active = false;
    };
  }, [pathname, navigate]);

  const activeNavigation = findActiveNavigation(pathname);
  const currentPage =
    selectedDocType ?? activeNavigation?.label ?? "Nodra Desk";
  const activeRoute: AppRoute | null =
    pathname === "/" ||
    pathname === "/jobs" ||
    pathname === "/form-components" ||
    pathname === "/form" ||
    pathname === "/resources" ||
    pathname === "/doctype-form"
      ? pathname
      : null;
  const activeTabId =
    activeRoute === "/doctype-form" && selectedDocType
      ? `/doctype-form:${selectedDocType}`
      : activeRoute;
  const [tabs, setTabs] = useState<WorkspaceTab[]>([]);
  const [accountMenuOpen, setAccountMenuOpen] = useState(false);
  const currentSession = readSession();

  async function signOut() {
    try {
      if (currentSession.token) await logout(currentSession.token);
    } catch {
      // Local sign-out still clears this browser session.
    }
    clearSession();
    setAuthReady(false);
    await navigate({
      to: "/login",
      search: { redirect: undefined },
    });
  }

  useEffect(() => {
    if (!activeRoute || !activeTabId) return;
    const search =
      activeRoute === "/doctype-form" && selectedDocType
        ? { doctype: selectedDocType }
        : undefined;

    setTabs((current) => {
      const existing = current.find((tab) => tab.id === activeTabId);
      if (existing) return current;
      return [
        ...current,
        { id: activeTabId, to: activeRoute, title: currentPage, search },
      ];
    });
  }, [activeRoute, activeTabId, currentPage, selectedDocType]);

  function navigateToTab(tab: WorkspaceTab) {
    if (tab.to === "/doctype-form" && tab.search) {
      void navigate({
        to: "/doctype-form",
        search: { doctype: tab.search.doctype },
      });
    } else {
      void navigate({ to: tab.to });
    }
  }

  function closeTab(tabId: string) {
    const index = tabs.findIndex((tab) => tab.id === tabId);
    if (index < 0 || tabs.length <= 1) return;
    const closingActive = tabs[index]?.id === activeTabId;
    const nextTabs = tabs.filter((tab) => tab.id !== tabId);
    setTabs(nextTabs);
    if (closingActive) {
      const nextTab = nextTabs[Math.max(0, index - 1)] ?? nextTabs[0];
      if (nextTab) navigateToTab(nextTab);
    }
  }

  const selectedId = activeNavigation?.id;
  const navigationItems: TreeMenuItem[] = navigationDefinition.map(
    (section) => ({
      ...section,
      children: section.children?.map((item) => {
        const destination = item.to;
        return {
          ...item,
          onSelect: destination
            ? () => {
                if (destination === "/doctype-form") {
                  void navigate({
                    to: "/doctype-form",
                    search: { doctype: undefined },
                  });
                } else {
                  void navigate({ to: destination });
                }
              }
            : undefined,
        };
      }),
    }),
  );

  if (pathname === "/login") return <Outlet />;
  if (!authReady)
    return <main className="auth-loading">Checking your session…</main>;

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

        <TreeMenu
          items={navigationItems}
          selectedId={selectedId}
          defaultExpandedIds={["workspace", "operations"]}
          ariaLabel="Application navigation"
        />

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
              window.localStorage.setItem(
                "nodra-desk.sidebar-collapsed",
                String(nextCollapsed),
              );
            }}
            aria-label={
              sidebarCollapsed
                ? "Open navigation panel"
                : "Collapse navigation panel"
            }
            aria-expanded={!sidebarCollapsed}
            title={
              sidebarCollapsed
                ? "Open navigation panel"
                : "Collapse navigation panel"
            }
          >
            {sidebarCollapsed ? (
              <PanelLeftOpen aria-hidden="true" />
            ) : (
              <PanelLeftClose aria-hidden="true" />
            )}
          </button>
          <div className="topbar-context">
            <span className="topbar-product">Nodra Desk</span>
            <span className="topbar-divider">/</span>
            <span className="topbar-current">{currentPage}</span>
          </div>
          <div className="topbar-account">
            <button
              type="button"
              className="topbar-account-trigger"
              aria-haspopup="menu"
              aria-expanded={accountMenuOpen}
              aria-label="Open account menu"
              onClick={() => setAccountMenuOpen((open) => !open)}
            >
              <span className="topbar-account-avatar" aria-hidden="true">
                {(currentSession.user?.email?.[0] ?? "U").toUpperCase()}
              </span>
              <span className="topbar-account-identity">
                <strong>{currentSession.user?.email ?? "Signed in"}</strong>
                <small>{currentSession.user?.roles?.[0] ?? "User"}</small>
              </span>
              <ChevronDown size={14} aria-hidden="true" />
            </button>
            {accountMenuOpen && (
              <div className="account-menu" role="menu" aria-label="Account">
                <div className="account-menu-heading">
                  <span className="account-menu-avatar" aria-hidden="true">
                    {(currentSession.user?.email?.[0] ?? "U").toUpperCase()}
                  </span>
                  <span>
                    <strong>{currentSession.user?.email ?? "Signed in"}</strong>
                    <small>Signed-in account</small>
                  </span>
                </div>
                <div className="account-menu-divider" />
                <Link
                  to="/account/profile"
                  className="account-menu-item"
                  role="menuitem"
                  onClick={() => setAccountMenuOpen(false)}
                >
                  <UserRound size={15} aria-hidden="true" />
                  Profile
                </Link>
                <Link
                  to="/account/security"
                  className="account-menu-item"
                  role="menuitem"
                  onClick={() => setAccountMenuOpen(false)}
                >
                  <ShieldCheck size={15} aria-hidden="true" />
                  Change password
                </Link>
                <div className="account-menu-divider" />
                <button
                  type="button"
                  className="account-menu-item account-menu-signout"
                  role="menuitem"
                  onClick={() => {
                    setAccountMenuOpen(false);
                    void signOut();
                  }}
                >
                  <LogOut size={15} aria-hidden="true" />
                  Sign out
                </button>
              </div>
            )}
          </div>
        </header>

        <WorkspaceTabs
          tabs={tabs}
          activeId={activeTabId}
          onSelect={navigateToTab}
          onClose={closeTab}
        />
        <main className="page-content">
          <Outlet />
        </main>
      </div>
      <AppFooter />
    </div>
  );
}
