import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { currentSession, login as performLogin, logout as performLogout } from "../api/auth";
import { sessionToken, setSessionToken } from "../api/client";
import type { AuthUser } from "../api/types";

type AuthContextValue = {
  user: AuthUser | null;
  isLoading: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
};
const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    let active = true;
    const restore = async () => {
      if (!sessionToken()) {
        if (active) setIsLoading(false);
        return;
      }
      try {
        const session = await currentSession();
        if (active) setUser(session.user);
      } catch {
        setSessionToken("");
        if (active) setUser(null);
      } finally {
        if (active) setIsLoading(false);
      }
    };
    void restore();
    const handleUnauthorized = () => { setSessionToken(""); setUser(null); };
    window.addEventListener("nodra:unauthorized", handleUnauthorized);
    return () => {
      active = false;
      window.removeEventListener("nodra:unauthorized", handleUnauthorized);
    };
  }, []);

  const login = useCallback(async (email: string, password: string) => {
    const result = await performLogin(email, password);
    setSessionToken(result.token);
    setUser(result.user);
  }, []);
  const logout = useCallback(async () => {
    try { await performLogout(); }
    finally { setSessionToken(""); setUser(null); }
  }, []);
  const value = useMemo(() => ({ user, isLoading, login, logout }), [user, isLoading, login, logout]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth must be used inside AuthProvider");
  return value;
}
