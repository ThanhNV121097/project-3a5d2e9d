import { useContent } from "../editable";
import type { NavGroup } from "../components/DashboardLayout";

/** The management area's menu, in content.json's words. */
export function useAdminNav(): NavGroup[] {
  const t = useContent<Record<string, string>>("admin.nav");
  return [
    { items: [{ to: "/admin", label: t.overview, icon: "dashboard" }] },
    { heading: t.groupMeetups, items: [{ to: "/admin/meetups", label: t.meetups }, { to: "/admin/responses", label: t.responses }, { to: "/admin/orders", label: t.orders }] },
    { heading: t.groupCatalogue, items: [{ to: "/admin/venues", label: t.venues }, { to: "/admin/menu-items", label: t.menu }, { to: "/admin/drinks", label: t.drinks }] },
    { items: [{ to: "/", label: t.backToSite, icon: "back" }] },
  ];
}
