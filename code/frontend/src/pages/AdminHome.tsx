import { useAdminOverview } from "../lib/mock/admin-sign-in-and-overview-figures-dashboard";
import AdminGate from "../components/AdminGate";
import AdminOverviewView from "../components/AdminOverviewView";

/** The figures are only asked for inside the gate: nobody but an admin triggers, or sees, them. */
function Figures() {
  const { overview, loading } = useAdminOverview();
  return <AdminOverviewView overview={overview} pending={loading} />;
}

/** The figures at a glance: meetups, answers, cups, bills paid and what is still owed. */
export default function AdminHome() {
  return (
    <AdminGate>
      <Figures />
    </AdminGate>
  );
}
