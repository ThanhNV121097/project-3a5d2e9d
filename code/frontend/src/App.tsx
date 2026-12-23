import { Route, Routes } from "react-router-dom";
import { Motion } from "./motion";
import SiteLayout from "./components/SiteLayout";
import Home from "./pages/Home";
import NotFound from "./pages/NotFound";

/**
 * The router. Every public page shares SiteLayout (starfield, header, footer);
 * the management area sits outside it, in its own shell. The last route is the
 * address the site does not have.
 */
export default function App() {
  return (
    <div className="min-h-screen bg-ground font-body text-[length:var(--size-body)] text-ink">
      {/* The motion the owner chose, on every page: keep this one line. */}
      <Motion />
      <Routes>
        <Route element={<SiteLayout />}>
          <Route path="/" element={<Home />} />
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </div>
  );
}
