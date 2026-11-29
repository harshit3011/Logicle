import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "@fontsource-variable/inter";
import "@fontsource-variable/jetbrains-mono";
import "./index.css";
import App from "./App";
import { APP_NAME, TAGLINE } from "./lib/brand";

document.title = `${APP_NAME} — daily interview prep`;
document.querySelector('meta[name="description"]')?.setAttribute("content", TAGLINE);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
