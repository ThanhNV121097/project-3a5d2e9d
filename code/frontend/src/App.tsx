import { lazy, Suspense } from "react";
import { Route, Routes } from "react-router-dom";
import { Motion } from "./motion";
import RequireSignIn from "./components/RequireSignIn";
import SiteLayout from "./components/SiteLayout";
import Account from "./pages/Account";
import Habits from "./pages/Habits";
import Home from "./pages/Home";
import Join from "./pages/Join";
import JoinOrder from "./pages/JoinOrder";
import JoinPay from "./pages/JoinPay";
import Meetup from "./pages/Meetup";
import MeetupSplit from "./pages/MeetupSplit";
import Meetups from "./pages/Meetups";
import NewMeetup from "./pages/NewMeetup";
import NotFound from "./pages/NotFound";
import Orders from "./pages/Orders";
import Policy from "./pages/Policy";
import SignIn from "./pages/SignIn";
import SignUp from "./pages/SignUp";
import Splitter from "./pages/Splitter";
import VenuePage from "./pages/VenuePage";
import Venues from "./pages/Venues";

// The management area is its own application: nothing of it is downloaded by a guest.
const AdminSignIn = lazy(() => import("./pages/AdminSignIn"));
const AdminHome = lazy(() => import("./pages/AdminHome"));
const AdminMeetups = lazy(() => import("./pages/AdminMeetups"));
const AdminResponses = lazy(() => import("./pages/AdminResponses"));
const AdminOrders = lazy(() => import("./pages/AdminOrders"));
const AdminVenues = lazy(() => import("./pages/AdminVenues"));
const AdminMenuItems = lazy(() => import("./pages/AdminMenuItems"));
const AdminDrinks = lazy(() => import("./pages/AdminDrinks"));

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
      <Suspense fallback={null}>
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
            <Route path="/join/:code" element={<Join />} />
            <Route path="/join/:code/order" element={<JoinOrder />} />
            <Route path="/join/:code/pay" element={<JoinPay />} />
            <Route path="/habits" element={<RequireSignIn><Habits /></RequireSignIn>} />
            <Route path="/account" element={<RequireSignIn><Account /></RequireSignIn>} />
            <Route path="/policies/returns" element={<Policy name="returns" />} />
            <Route path="/policies/delivery" element={<Policy name="delivery" />} />
            <Route path="/policies/privacy" element={<Policy name="privacy" />} />
            <Route path="/policies/terms" element={<Policy name="terms" />} />
            <Route path="*" element={<NotFound />} />
          </Route>
          <Route path="/admin/sign-in" element={<AdminSignIn />} />
          <Route path="/admin" element={<AdminHome />} />
          <Route path="/admin/meetups" element={<AdminMeetups />} />
          <Route path="/admin/responses" element={<AdminResponses />} />
          <Route path="/admin/orders" element={<AdminOrders />} />
          <Route path="/admin/venues" element={<AdminVenues />} />
          <Route path="/admin/menu-items" element={<AdminMenuItems />} />
          <Route path="/admin/drinks" element={<AdminDrinks />} />
        </Routes>
      </Suspense>
    </div>
  );
}
