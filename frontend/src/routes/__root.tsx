import { useEffect, useRef, useState } from "react";
import { ChevronDown, LogOut, PanelLeftClose, PanelLeftOpen, Search, Settings, ShieldCheck, UserRound } from "lucide-react";
import {
  WorkspaceTabs,
  type WorkspaceTab,
} from "../components/layout/workspace-tabs";
import { AppFooter } from "../components/layout/app-footer";
import { GlobalCommandWindow, type GlobalCommandItem } from "../components/command/global-command-window";
import { GlobalKeyboardNavigation } from "../components/keyboard/global-keyboard-navigation";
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


export const Route = createRootRoute({
  component: RootComponent,
});

function RootComponent() {
  const [isCompactWindow, setIsCompactWindow] = useState(false);
  const [authReady, setAuthReady] = useState(false);
  const sessionValidation = useRef<{
    token: string;
    promise: ReturnType<typeof getCurrentSession>;
  } | null>(null);
  const validatedToken = useRef("");
  const pathnameRef = useRef("/");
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
    (pathname === "/doctype-form" || pathname === "/doctype-detail") && typeof routeSearch.doctype === "string"
      ? routeSearch.doctype
      : undefined;
  const selectedDocumentName =
    pathname === "/doctype-form" && typeof routeSearch.name === "string"
      ? routeSearch.name
      : undefined;
  const navigate = useNavigate();

  useEffect(() => {
    pathnameRef.current = pathname;
  }, [pathname]);

  useEffect(() => {
    const validateSession = (token: string) => {
      if (!token) {
        sessionValidation.current = null;
        validatedToken.current = "";
        if (pathnameRef.current === "/login") {
          setAuthReady(true);
          return;
        }
        setAuthReady(false);
        void navigate({
          to: "/login",
          search: { redirect: pathnameRef.current },
        });
        return;
      }

      if (validatedToken.current === token) return;

      validatedToken.current = token;
      setAuthReady(false);
      const pending = sessionValidation.current;
      const validation =
        pending?.token === token ? pending.promise : getCurrentSession(token);
      if (pending?.token !== token) {
        sessionValidation.current = { token, promise: validation };
      }

      void validation
        .then((session) => {
          if (readSession().token !== token) return;
          saveSession(token, session.user, session.expires_at);
          setAuthReady(true);
        })
        .catch(() => {
          if (readSession().token !== token) return;
          validatedToken.current = "";
          sessionValidation.current = null;
          clearSession();
          void navigate({
            to: "/login",
            search: { redirect: pathnameRef.current },
          });
        })
        .finally(() => {
          if (sessionValidation.current?.promise === validation) {
            sessionValidation.current = null;
          }
        });
    };

    const checkStoredSession = () => {
      const { token } = readSession();
      validateSession(token);
    };

    checkStoredSession();
    window.addEventListener("nodra:session-updated", checkStoredSession);

    return () => {
      window.removeEventListener("nodra:session-updated", checkStoredSession);
    };
  }, [navigate]);

  const activeNavigation = findActiveNavigation(pathname);
  const currentPage =
    selectedDocumentName ?? selectedDocType ?? activeNavigation?.label ?? "Nodra Desk";
  const activeRoute: AppRoute | null =
    pathname === "/" ||
    pathname === "/form-components" ||
    pathname === "/form" ||
    pathname === "/resources" ||
    pathname === "/documents" ||
    pathname === "/doctype-manager" ||
    pathname === "/doctype-form" ||
    pathname === "/doctype-detail" ||
    pathname === "/admin/users" ||
    pathname === "/admin/roles" ||
    pathname === "/admin/audit"
      ? pathname
      : null;
  const activeTabId =
    activeRoute === "/doctype-form" && selectedDocType
      ? `${activeRoute}:${selectedDocType}:${selectedDocumentName ?? "new"}`
      : activeRoute === "/doctype-detail" && selectedDocType
        ? `${activeRoute}:${selectedDocType}`
        : activeRoute;
  const [tabs, setTabs] = useState<WorkspaceTab[]>([]);
  const [commandOpen, setCommandOpen] = useState(false);
  const [accountMenuOpen, setAccountMenuOpen] = useState(false);
  const accountMenuRef = useRef<HTMLDivElement>(null);
  const [sidebarSettingsOpen, setSidebarSettingsOpen] = useState(false);
  const sidebarSettingsRef = useRef<HTMLDivElement>(null);
  const [accountSession, setAccountSession] = useState(() => readSession());

  useEffect(() => {
    const refreshAccount = () => setAccountSession(readSession());
    window.addEventListener("nodra:session-updated", refreshAccount);
    return () => window.removeEventListener("nodra:session-updated", refreshAccount);
  }, []);

  useEffect(() => {
    function handleGlobalShortcut(event: KeyboardEvent) {
      if (
        !event.defaultPrevented &&
        !event.isComposing &&
        !event.repeat &&
        !event.altKey &&
        (event.ctrlKey || event.metaKey) &&
        event.key.toLowerCase() === "k"
      ) {
        event.preventDefault();
        event.stopPropagation();
        setCommandOpen((open) => !open);
        return;
      }
      if (event.key === "Escape" && commandOpen) {
        event.preventDefault();
        setCommandOpen(false);
      }
    }
    document.addEventListener("keydown", handleGlobalShortcut);
    return () => document.removeEventListener("keydown", handleGlobalShortcut);
  }, [commandOpen]);

  function openCommandItem(item: GlobalCommandItem) {
    setCommandOpen(false);
    if (item.to === "/doctype-form") {
      void navigate({
        to: "/doctype-form",
        search: { doctype: undefined, name: undefined },
      });
      return;
    }
    void navigate({ to: item.to });
  }

  const accountEmail = accountSession.user?.email ?? "";
  const accountName = accountSession.user?.name || accountEmail.split("@")[0] || "User";

  useEffect(() => {
    if (!sidebarSettingsOpen) return;
    function handlePointerDown(event: PointerEvent) {
      if (
        event.target instanceof Node &&
        !sidebarSettingsRef.current?.contains(event.target)
      ) {
        setSidebarSettingsOpen(false);
      }
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") setSidebarSettingsOpen(false);
    }
    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [sidebarSettingsOpen]);

  useEffect(() => {
    if (!accountMenuOpen) return;
    function handlePointerDown(event: PointerEvent) {
      if (
        event.target instanceof Node &&
        !accountMenuRef.current?.contains(event.target)
      ) {
        setAccountMenuOpen(false);
      }
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") setAccountMenuOpen(false);
    }
    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [accountMenuOpen]);

  async function signOut() {
    try {
      if (accountSession.token) await logout(accountSession.token);
    } catch {
      // Local sign-out still clears this browser session.
    }
    clearSession();
    sessionValidation.current = null;
    setAuthReady(false);
    await navigate({
      to: "/login",
      search: { redirect: undefined },
    });
  }

  useEffect(() => {
    if (!activeRoute || !activeTabId) return;
    const search =
      (activeRoute === "/doctype-form" || activeRoute === "/doctype-detail") && selectedDocType
        ? { doctype: selectedDocType, ...(activeRoute === "/doctype-form" && selectedDocumentName ? { name: selectedDocumentName } : {}) }
        : undefined;

    setTabs((current) => {
      const existing = current.find((tab) => tab.id === activeTabId);
      if (existing) return current;
      return [
        ...current,
        { id: activeTabId, to: activeRoute, title: currentPage, search },
      ];
    });
  }, [activeRoute, activeTabId, currentPage, selectedDocType, selectedDocumentName]);

  function navigateToTab(tab: WorkspaceTab) {
    if (tab.to === "/doctype-form" && tab.search) {
      void navigate({
        to: "/doctype-form",
        search: { doctype: tab.search.doctype ?? undefined, name: tab.search.name },
      });
    } else if (tab.to === "/doctype-detail" && tab.search) {
      void navigate({
        to: "/doctype-detail",
        search: { doctype: tab.search.doctype ?? "" },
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
  const visibleNavigationDefinition = navigationDefinition.filter(
    (section) => section.id !== "administration" || accountSession.user?.roles.includes("Administrator"),
  );
  const navigationItems: TreeMenuItem[] = visibleNavigationDefinition.map(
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
                    search: { doctype: undefined, name: undefined },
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
          collapsed={sidebarCollapsed}
          defaultExpandedIds={["workspace", "operations"]}
          ariaLabel="Application navigation"
        />

        <div className="sidebar-actions">
          <div className="sidebar-settings" ref={sidebarSettingsRef}>
            <button
              type="button"
              className="sidebar-action sidebar-settings-trigger"
              aria-haspopup="menu"
              aria-expanded={sidebarSettingsOpen}
              title="Settings"
              onClick={() => setSidebarSettingsOpen((open) => !open)}
            >
              <Settings size={16} aria-hidden="true" />
              <span>Settings</span>
            </button>
            {sidebarSettingsOpen && (
              <div className="sidebar-settings-menu" role="menu" aria-label="Settings">
                <Link
                  to="/account/profile"
                  className="sidebar-settings-item"
                  role="menuitem"
                  onClick={() => setSidebarSettingsOpen(false)}
                >
                  <UserRound size={15} aria-hidden="true" />
                  Profile
                </Link>
                <Link
                  to="/account/security"
                  className="sidebar-settings-item"
                  role="menuitem"
                  onClick={() => setSidebarSettingsOpen(false)}
                >
                  <ShieldCheck size={15} aria-hidden="true" />
                  Change password
                </Link>
              </div>
            )}
          </div>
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
          <button
            type="button"
            className="global-command-trigger"
            onClick={() => setCommandOpen(true)}
            aria-label="Open command window"
            title="Search screens (Ctrl+K)"
          >
            <Search size={14} aria-hidden="true" />
            <span>Search</span>
            <kbd>Ctrl K</kbd>
          </button>
          <div className="topbar-account" ref={accountMenuRef}>
            <button
              type="button"
              className="topbar-account-trigger"
              aria-haspopup="menu"
              aria-expanded={accountMenuOpen}
              aria-label="Open account menu"
              onClick={() => setAccountMenuOpen((open) => !open)}
            >
              <span className="topbar-account-name">{accountName}</span>
              <ChevronDown size={13} aria-hidden="true" />
            </button>
            {accountMenuOpen && (
              <div className="account-menu" role="menu" aria-label="Account">
                <div className="account-menu-heading">
                  <strong>{accountName}</strong>
                  <small>{accountEmail || "Email not available"}</small>
                  <small>
                    {accountSession.user?.roles?.length
                      ? accountSession.user.roles.join(", ")
                      : "No roles assigned"}
                  </small>
                </div>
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
      <GlobalCommandWindow
        open={commandOpen}
        items={visibleNavigationDefinition}
        onClose={() => setCommandOpen(false)}
        onSelect={openCommandItem}
      />
      <GlobalKeyboardNavigation />
      <AppFooter />
    </div>
  );
}
