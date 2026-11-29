import { readJSON, writeJSON } from "./storage";

function uuid(): string {
  if (typeof crypto.randomUUID === "function") return crypto.randomUUID();
  // RFC 4122 v4 from getRandomValues (older Safari)
  const b = crypto.getRandomValues(new Uint8Array(16));
  b[6] = (b[6]! & 0x0f) | 0x40;
  b[8] = (b[8]! & 0x3f) | 0x80;
  const h = [...b].map((x) => x.toString(16).padStart(2, "0")).join("");
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

/** Anonymous per-browser id, created on first use. This is the seam where a logged-in user id goes later. */
export function deviceId(): string {
  let id = readJSON<string | null>("device", null);
  if (!id) {
    id = uuid();
    writeJSON("device", id);
  }
  return id;
}
