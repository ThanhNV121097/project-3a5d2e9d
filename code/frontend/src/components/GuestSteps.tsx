import { NavLink } from "react-router-dom";
import { T, useContent } from "../editable";
import { chip, chipOn } from "../lib/ui";

/** The three things a guest does, as one row of pills: answer, order, pay. */
export default function GuestSteps({ code }: { code: string }) {
  const label = useContent<string>("pages.join.steps.label");
  const steps = [
    { to: `/join/${code}`, k: "answer", end: true },
    { to: `/join/${code}/order`, k: "drinks", end: false },
    { to: `/join/${code}/pay`, k: "pay", end: false },
  ];
  return (
    <nav aria-label={label} className="flex flex-wrap gap-2">
      {steps.map((s) => (
        <NavLink key={s.k} to={s.to} end={s.end} className={({ isActive }) => `${chip} ${isActive ? chipOn : ""}`}><T k={`pages.join.steps.${s.k}`} /></NavLink>
      ))}
    </nav>
  );
}
