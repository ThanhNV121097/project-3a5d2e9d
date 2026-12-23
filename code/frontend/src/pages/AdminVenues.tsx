import AdminGate from "../components/AdminGate";
import ListPage from "../components/admin/ListPage";
import Logo from "../components/Logo";
import { useContent } from "../editable";
import { useAdminNav } from "../lib/useAdminNav";

/** The ready-made venues a group can pick from: its columns and form come from src/data/schema.json. */
export default function AdminVenues() {
  const nav = useAdminNav();
  const title = useContent<string>("admin.pages.venues");
  return (
    <AdminGate>
      <ListPage collection="venues" title={title} nav={nav} brand={<Logo />} />
    </AdminGate>
  );
}
