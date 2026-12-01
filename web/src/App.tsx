import { lazy, Suspense } from "react";
import { BrowserRouter, Route, Routes } from "react-router";
import { ErrorBoundary } from "./components/ErrorBoundary";
import { Spinner } from "./components/ui";
import { Layout } from "./components/Layout";
import { usePageTitle } from "./lib/brand";
import { TodayPage } from "./features/daily/TodayPage";

// Practice and Profile load on demand; the daily page stays in the main bundle.
const PracticePage = lazy(() => import("./features/practice/PracticePage").then((m) => ({ default: m.PracticePage })));
const ProfilePage = lazy(() => import("./features/profile/ProfilePage").then((m) => ({ default: m.ProfilePage })));

function NotFound() {
  usePageTitle("Not found");
  return (
    <div className="py-16 text-center">
      <p className="font-mono text-5xl text-muted">404</p>
      <p className="mt-3 text-muted">Nothing here.</p>
    </div>
  );
}

export default function App() {
  return (
    <BrowserRouter>
      <Layout>
        <ErrorBoundary>
          <Suspense fallback={<Spinner className="mt-10" />}>
            <Routes>
              <Route path="/" element={<TodayPage />} />
              <Route path="/practice" element={<PracticePage />} />
              <Route path="/profile" element={<ProfilePage />} />
              <Route path="*" element={<NotFound />} />
            </Routes>
          </Suspense>
        </ErrorBoundary>
      </Layout>
    </BrowserRouter>
  );
}
