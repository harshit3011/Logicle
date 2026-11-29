// The app name and brand constants come from config/app.json — the same file the Go API embeds.
// Rename the app there, not here.
import app from "../../../config/app.json";

export const APP_NAME: string = app.name;
export const TAGLINE: string = app.tagline;
export const SITE_URL: string = app.siteUrl;
export const LAUNCH_DATE: string = app.launchDate;
