import { useContent } from "../editable";
import { useAdminNav } from "../lib/useAdminNav";
import AdminGate from "./AdminGate";
import ListPage from "./admin/ListPage";
import Logo from "./Logo";

/** One collection as a management list: its columns and its form come from src/data/schema.json. */
export default function AdminList({ collection, page }: { collection: string; page: string }) {
  const nav = useAdminNav();
  const title = useContent<string>(`admin.pages.${page}`);
  return (
    <AdminGate>
      <ListPage collection={collection} title={title} nav={nav} brand={<Logo />} />
    </AdminGate>
  );
}
