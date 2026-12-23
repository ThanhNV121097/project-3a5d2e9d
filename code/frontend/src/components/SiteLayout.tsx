import { Outlet } from "react-router-dom";
import Backdrop from "./Backdrop";
import ContactDock from "./ContactDock";
import SiteFooter from "./SiteFooter";
import SiteHeader from "./SiteHeader";

/** The shell every public page sits in: starfield behind, header on top, footer below. */
export default function SiteLayout() {
  return (
    <div className="relative min-h-screen overflow-x-clip">
      <Backdrop />
      <SiteHeader />
      <main className="relative z-10">
        <Outlet />
      </main>
      <SiteFooter />
      <ContactDock />
    </div>
  );
}
