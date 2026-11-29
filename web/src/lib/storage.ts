// localStorage that never throws (private mode, quota, disabled storage) — the game must still work.
import { useCallback, useEffect, useRef, useState } from "react";

const PREFIX = "logicle:";

export function readJSON<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(PREFIX + key);
    return raw === null ? fallback : (JSON.parse(raw) as T);
  } catch {
    return fallback;
  }
}

export function writeJSON(key: string, value: unknown): void {
  try {
    localStorage.setItem(PREFIX + key, JSON.stringify(value));
  } catch {
    /* storage unavailable: state just won't survive a refresh */
  }
}

export function removeKey(key: string): void {
  try {
    localStorage.removeItem(PREFIX + key);
  } catch {
    /* ignore */
  }
}

/** useState persisted under key. Changing key loads that key's value. */
export function usePersistentState<T>(key: string, initial: () => T): [T, (update: T | ((prev: T) => T)) => void] {
  const [state, setState] = useState<T>(() => readJSON<T>(key, initial()));
  const keyRef = useRef(key);
  const stateRef = useRef(state);
  useEffect(() => {
    if (keyRef.current !== key) {
      keyRef.current = key;
      stateRef.current = readJSON<T>(key, initial());
      setState(stateRef.current);
    }
    // initial is intentionally not a dependency
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key]);
  // Compute and persist eagerly (not inside a React updater): if the component unmounts in the
  // same render — e.g. the parent swaps views when a game finishes — the write still lands.
  const set = useCallback((update: T | ((prev: T) => T)) => {
    const next = typeof update === "function" ? (update as (p: T) => T)(stateRef.current) : update;
    stateRef.current = next;
    writeJSON(keyRef.current, next);
    setState(next);
  }, []);
  return [state, set];
}
