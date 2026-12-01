import { BrowserRouter, Route, Routes } from "react-router";
import { Layout } from "./components/Layout";
import { TodayPage } from "./features/daily/TodayPage";
import { PracticePage } from "./features/practice/PracticePage";
import { ProfilePage } from "./features/profile/ProfilePage";

function NotFound() {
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
        <Routes>
          <Route path="/" element={<TodayPage />} />
          <Route path="/practice" element={<PracticePage />} />
          <Route path="/profile" element={<ProfilePage />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </Layout>
    </BrowserRouter>
  );
}
