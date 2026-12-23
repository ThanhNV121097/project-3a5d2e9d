import AdminGate from "../components/AdminGate";
import ListPage from "../components/admin/ListPage";
import Logo from "../components/Logo";
import { useContent } from "../editable";
import { useAdminNav } from "../lib/useAdminNav";

/** Every venue's menu: a drink, its size M price and what size L adds. */
export default function AdminMenuItems() {
  const nav = useAdminNav();
  const title = useContent<string>("admin.pages.menu");
  return (
    <AdminGate>
      <ListPage collection="menu_items" title={title} nav={nav} brand={<Logo />} />
    </AdminGate>
  );
}
