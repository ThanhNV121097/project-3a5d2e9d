import { usePageMeta } from "../seo";
import { useHabitsStats } from "../lib/habits-basic-personal-statistics";
import HabitsView from "../components/HabitsView";

/** What the history says about the signed-in person: usual free times, drinks, places, who pays and who owes. */
export default function Habits() {
  usePageMeta("pages.habits.title", "pages.habits.description");
  const stats = useHabitsStats();
  return stats ? <HabitsView stats={stats} /> : null;
}
