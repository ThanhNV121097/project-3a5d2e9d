import { Route, Routes } from "react-router-dom";
import { Motion } from "./motion";
import RequireSignIn from "./components/RequireSignIn";
import SiteLayout from "./components/SiteLayout";
import Home from "./pages/Home";
import Meetup from "./pages/Meetup";
import MeetupSplit from "./pages/MeetupSplit";
import Meetups from "./pages/Meetups";
import NewMeetup from "./pages/NewMeetup";
import NotFound from "./pages/NotFound";
import Orders from "./pages/Orders";
import SignIn from "./pages/SignIn";
import SignUp from "./pages/SignUp";
import Splitter from "./pages/Splitter";
import VenuePage from "./pages/VenuePage";
import Venues from "./pages/Venues";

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
          <Route path="/venues" element={<Venues />} />
          <Route path="/venues/:id" element={<VenuePage />} />
          <Route path="/split" element={<Splitter />} />
          <Route path="/sign-in" element={<SignIn />} />
          <Route path="/sign-up" element={<SignUp />} />
          <Route path="/meetups" element={<RequireSignIn><Meetups /></RequireSignIn>} />
          <Route path="/meetups/new" element={<RequireSignIn><NewMeetup /></RequireSignIn>} />
          <Route path="/meetups/:id" element={<RequireSignIn><Meetup /></RequireSignIn>} />
          <Route path="/meetups/:id/orders" element={<RequireSignIn><Orders /></RequireSignIn>} />
          <Route path="/meetups/:id/split" element={<RequireSignIn><MeetupSplit /></RequireSignIn>} />
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </div>
  );
}
