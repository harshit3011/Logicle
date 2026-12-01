import type { ReactNode } from "react";
import { Link, NavLink } from "react-router";
import { APP_NAME } from "../lib/brand";
import { useTheme } from "../lib/theme";
import { MoonIcon, SunIcon } from "./icons";

function Logo() {
  return (
    <span aria-hidden className="grid grid-cols-2 gap-[3px]">
      <span className="h-2.5 w-2.5 rounded-[2px] bg-success" />
      <span className="h-2.5 w-2.5 rounded-[2px] bg-success" />
      <span className="h-2.5 w-2.5 rounded-[2px] bg-attention" />
      <span className="h-2.5 w-2.5 rounded-[2px] bg-border" />
    </span>
  );
}

const nav = [
  { to: "/", label: "Today" },
  { to: "/practice", label: "Practice" },
  { to: "/profile", label: "Profile" },
];

export function Layout({ children }: { children: ReactNode }) {
  const [theme, toggleTheme] = useTheme();
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="sticky top-0 z-10 border-b border-border bg-surface/95 backdrop-blur">
        <div className="mx-auto flex h-14 max-w-3xl items-center gap-4 px-4 sm:gap-6">
          <Link to="/" className="inline-flex items-center gap-2.5 font-semibold tracking-tight">
            <Logo />
            {APP_NAME}
          </Link>
          <nav className="flex gap-0.5 text-sm sm:gap-1">
            {nav.map((n) => (
              <NavLink
                key={n.to}
                to={n.to}
                end
                className={({ isActive }) =>
                  `rounded-md px-2.5 py-1.5 sm:px-3 ${isActive ? "bg-surface-2 text-fg" : "text-muted hover:text-fg"}`
                }
              >
                {n.label}
              </NavLink>
            ))}
          </nav>
          <button
            type="button"
            onClick={toggleTheme}
            aria-label={theme === "dark" ? "Switch to light theme" : "Switch to dark theme"}
            title={theme === "dark" ? "Light theme" : "Dark theme"}
            className="ml-auto grid h-8 w-8 place-items-center rounded-md text-muted hover:bg-surface-2 hover:text-fg"
          >
            {theme === "dark" ? <SunIcon /> : <MoonIcon />}
          </button>
        </div>
      </header>
      <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-6 sm:py-8">{children}</main>
      <footer className="border-t border-border py-6 text-center text-xs text-muted">
        A new challenge every day at 00:00 UTC.
      </footer>
    </div>
  );
}
