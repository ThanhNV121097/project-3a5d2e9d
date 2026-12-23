import AdminGate from "../components/AdminGate";
import ListPage from "../components/admin/ListPage";
import Logo from "../components/Logo";
import { useContent } from "../editable";
import { useAdminNav } from "../lib/useAdminNav";

/** The drinks guests have ordered, one line each. */
export default function AdminOrders() {
  const nav = useAdminNav();
  const title = useContent<string>("admin.pages.orders");
  return (
    <AdminGate>
      <ListPage collection="orders" title={title} nav={nav} brand={<Logo />} />
    </AdminGate>
  );
}
