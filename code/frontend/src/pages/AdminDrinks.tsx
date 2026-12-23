import AdminGate from "../components/AdminGate";
import ListPage from "../components/admin/ListPage";
import Logo from "../components/Logo";
import { useContent } from "../editable";
import { useAdminNav } from "../lib/useAdminNav";

/** The drinks shown as tiles on the home page and the sign-in screens. */
export default function AdminDrinks() {
  const nav = useAdminNav();
  const title = useContent<string>("admin.pages.drinks");
  return (
    <AdminGate>
      <ListPage collection="drinks" title={title} nav={nav} brand={<Logo />} />
    </AdminGate>
  );
}
