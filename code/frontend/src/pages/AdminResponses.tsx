import AdminGate from "../components/AdminGate";
import ListPage from "../components/admin/ListPage";
import Logo from "../components/Logo";
import { useContent } from "../editable";
import { useAdminNav } from "../lib/useAdminNav";

/** The survey answers guests have sent. */
export default function AdminResponses() {
  const nav = useAdminNav();
  const title = useContent<string>("admin.pages.responses");
  return (
    <AdminGate>
      <ListPage collection="responses" title={title} nav={nav} brand={<Logo />} />
    </AdminGate>
  );
}
