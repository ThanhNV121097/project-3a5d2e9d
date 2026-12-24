import { useState } from "react";
import { Link } from "react-router-dom";
import { T } from "../editable";
import { usePageMeta } from "../seo";
import { btnOutline, btnPrimary, h1, wrap } from "../lib/ui";
import CopyLink from "../components/CopyLink";
import Eyebrow from "../components/Eyebrow";
import NewMeetupForm from "../components/NewMeetupForm";

function Done({ code, id, again }: { code: string; id: string; again: () => void }) {
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={`${wrap} max-w-3xl`} data-testid="meetup-created">
        <Eyebrow k="pages.newmeetup.done.eyebrow" />
        <T k="pages.newmeetup.done.title" as="h1" className={`mt-6 ${h1}`} />
        <T k="pages.newmeetup.done.lede" as="p" className="mt-4 max-w-[52ch] text-ink-soft" />
        <div className="mt-8"><CopyLink code={code} /></div>
        <div className="mt-8 flex flex-wrap gap-3">
          <Link to={`/meetups/${id}`} className={btnPrimary}><T k="pages.newmeetup.done.open" /></Link>
          <button type="button" onClick={again} className={btnOutline}><T k="pages.newmeetup.done.another" /></button>
        </div>
      </div>
    </section>
  );
}

export default function NewMeetup() {
  usePageMeta("pages.newmeetup.title", "pages.newmeetup.description");
  const [done, setDone] = useState<{ code: string; id: string } | null>(null);
  // A new key is a new form: "Make another" starts from the defaults, not from the last meetup.
  const [round, setRound] = useState(0);
  if (done) return <Done {...done} again={() => { setDone(null); setRound((n) => n + 1); }} />;
  return <NewMeetupForm key={round} onCreated={setDone} />;
}
