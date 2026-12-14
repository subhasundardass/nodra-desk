import { useEffect, useState } from "react";

export function AppFooter() {
  const [now, setNow] = useState(() => new Date());
  const [capsLock, setCapsLock] = useState(false);
  const [numLock, setNumLock] = useState(false);

  useEffect(() => {
    const timer = window.setInterval(() => setNow(new Date()), 1000);
    const updateLocks = (event: KeyboardEvent) => {
      if (event.type === "keydown" && !event.repeat && event.code === "CapsLock") {
        setCapsLock(event.getModifierState("CapsLock"));
      } else if (event.type === "keydown" && !event.repeat && event.code === "NumLock") {
        setNumLock(event.getModifierState("NumLock"));
      } else {
        setCapsLock(event.getModifierState("CapsLock"));
        setNumLock(event.getModifierState("NumLock"));
      }
    };
    window.addEventListener("keydown", updateLocks, true);
    window.addEventListener("keyup", updateLocks, true);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener("keydown", updateLocks, true);
      window.removeEventListener("keyup", updateLocks, true);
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
        <time className="footer-clock" dateTime={now.toISOString()}>{date} {time}</time>
        <span className="footer-version">Nodra Desk</span>
      </div>
    </footer>
  );
}
