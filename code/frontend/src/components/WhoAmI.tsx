import { T, useContent } from "../editable";
import { saveGuest } from "../lib/mock/guest";
import { fieldLabel, panel } from "../lib/ui";
import Select from "./Select";

/** A guest has no account, so when the browser does not know them yet they pick their own name from the group. */
export default function WhoAmI({ code, people, k }: { code: string; people: string[]; k: string }) {
  const choose = useContent<string>(`${k}.choose`);
  return (
    <div className={`${panel} max-w-md p-6`}>
      <label htmlFor="who-am-i" className={fieldLabel}><T k={`${k}.whoami`} /></label>
      <Select id="who-am-i" value="" placeholder={choose} options={people.map((p) => ({ value: p, label: p }))} onChange={(name) => saveGuest(code, { name, contact: "" })} />
    </div>
  );
}
