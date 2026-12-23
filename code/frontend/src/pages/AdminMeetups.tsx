import AdminGate from "../components/AdminGate";
import ListPage from "../components/admin/ListPage";
import Logo from "../components/Logo";
import { useContent } from "../editable";
import { useAdminNav } from "../lib/useAdminNav";

/** Every meetup organizers have opened, newest change first. */
export default function AdminMeetups() {
  const nav = useAdminNav();
  const title = useContent<string>("admin.pages.meetups");
  return (
    <AdminGate>
      <ListPage collection="meetups" title={title} nav={nav} brand={<Logo />} />
    </AdminGate>
  );
}
