// Dark is the default look; light is opt-in and remembered. index.html applies the saved choice
// before first paint (no flash), using the same storage key.
import { useCallback, useState } from "react";
import { readJSON, writeJSON } from "./storage";

export type Theme = "dark" | "light";
const KEY = "theme";

function apply(t: Theme) {
  document.documentElement.dataset.theme = t;
  document.querySelector('meta[name="theme-color"]')?.setAttribute("content", t === "light" ? "#ffffff" : "#0d1117");
}

export function useTheme(): [Theme, () => void] {
  const [theme, setTheme] = useState<Theme>(() => (readJSON<Theme>(KEY, "dark") === "light" ? "light" : "dark"));
  const toggle = useCallback(() => {
    setTheme((t) => {
      const next: Theme = t === "dark" ? "light" : "dark";
      writeJSON(KEY, next);
      apply(next);
      return next;
    });
  }, []);
  return [theme, toggle];
}
