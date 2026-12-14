import { useEffect, useState } from "react";

function readLockState(key: "CapsLock" | "NumLock") {
  return typeof window !== "undefined" ? Boolean((window as Window & { __lockStates?: Record<string, boolean> }).__lockStates?.[key]) : false;
}

export function AppFooter() {
  const [now, setNow] = useState(() => new Date());
  const [capsLock, setCapsLock] = useState<boolean | null>(null);
  const [numLock, setNumLock] = useState<boolean | null>(null);

  useEffect(() => {
    const timer = window.setInterval(() => setNow(new Date()), 1000);
    const updateLocks = (event: KeyboardEvent) => {
      setCapsLock(event.getModifierState("CapsLock"));
      setNumLock(event.getModifierState("NumLock"));
    };
    window.addEventListener("keydown", updateLocks);
    window.addEventListener("keyup", updateLocks);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener("keydown", updateLocks);
      window.removeEventListener("keyup", updateLocks);
    };
  }, []);

  const date = new Intl.DateTimeFormat(undefined, { weekday: "short", day: "2-digit", month: "short", year: "numeric" }).format(now);
  const time = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit", second: "2-digit" }).format(now);

  return (
    <footer className="app-footer" aria-label="Workspace status">
      <div className="footer-left">
        <span className="footer-workspace"><span className="status-dot" /> Local workspace</span>
        <span className="footer-environment">Development</span>
      </div>
      <div className="footer-right">
        <span className={`footer-lock${numLock ? " active" : ""}`} title="Numeric keypad status">NUM</span>
        <span className={`footer-lock${capsLock ? " active" : ""}`} title="Capital letters status">CAPS</span>
        <time className="footer-clock" dateTime={now.toISOString()}>
          <span>{time}</span><span>{date}</span>
        </time>
        <span className="footer-version">Nodra Desk</span>
      </div>
    </footer>
  );
}
