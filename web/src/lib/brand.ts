// The app name and brand constants come from config/app.json — the same file the Go API embeds.
// Rename the app there, not here.
import { useEffect } from "react";
import app from "../../../config/app.json";

export const APP_NAME: string = app.name;
export const TAGLINE: string = app.tagline;
export const SITE_URL: string = app.siteUrl;
export const LAUNCH_DATE: string = app.launchDate;

/** Sets the tab title for a page: "Practice · Logicle"; no argument gives the default title. */
export function usePageTitle(page?: string): void {
  useEffect(() => {
    document.title = page ? `${page} · ${APP_NAME}` : `${APP_NAME} — daily interview prep`;
  }, [page]);
}
