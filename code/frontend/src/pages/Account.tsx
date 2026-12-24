import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { usePageMeta } from "../seo";
import { saveAccountProfile, useProfile, useProfileStatus, type Profile } from "../lib/organizer-sign-up-and-sign-in";
import { signOut, useSession } from "../lib/session";
import { BANKS, vietQrPayload } from "../lib/vietqr";
import { btnOutline, btnPrimary, chip, chipOn, field, fieldLabel, panel, wrap } from "../lib/ui";
import Icon from "../components/Icon";
import SocialIcon from "../components/SocialIcon";
import PageHead from "../components/PageHead";
import QrCard from "../components/QrCard";
import Select from "../components/Select";

const CHANNELS = ["email", "zalo"] as const;

/** "Saved" after a save that went through; the failure line, announced at once, after one that did not. */
function SaveNote({ ok, saved }: { ok: boolean; saved: string }) {
  return ok ? (
    <span role="status" className="flex items-center gap-2 text-sm"><Icon name="check" size={16} className="text-accent" /><T k={saved} /></span>
  ) : (
    <span role="alert" className="flex items-center gap-2 text-sm text-danger"><Icon name="alert" size={16} className="shrink-0" /><T k="pages.account.failed" /></span>
  );
}

/** Where the money goes (typed once by the organizer, never made up) and how reminders are sent. */
export default function Account() {
  usePageMeta("pages.account.title", "pages.account.description");
  const navigate = useNavigate();
  const session = useSession();
  const profile = useProfile();
  const loaded = useProfileStatus();
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <PageHead page="account">
          <p className="text-sm text-ink-soft"><T k="pages.account.signedIn" /> <span className="font-semibold text-ink">{session?.name}</span></p>
          <button type="button" onClick={() => { signOut(); navigate("/"); }} className={btnOutline}><Icon name="logout" size={16} /><T k="pages.account.signOut" /></button>
        </PageHead>
        {/* The panels start from the stored values, so they are drawn once those have arrived. */}
        {loaded === "ready" && <AccountPanels key={session?.email} profile={profile} />}
        {loaded === "failed" && (
          <p role="alert" className="mt-12 flex items-center gap-2 text-sm text-danger"><Icon name="alert" size={16} className="shrink-0" /><T k="pages.account.loadFailed" /></p>
        )}
      </div>
    </section>
  );
}

function AccountPanels({ profile }: { profile: Profile }) {
  const [bank, setBank] = useState(profile.bank);
  const [account, setAccount] = useState(profile.account);
  const [holder, setHolder] = useState(profile.holder);
  const [channel, setChannel] = useState(profile.channel);
  const [day, setDay] = useState(profile.dayBefore);
  const [hour, setHour] = useState(profile.hourBefore);
  const [status, setStatus] = useState<{ panel: "bank" | "reminders"; ok: boolean } | null>(null);
  const choose = useContent<string>("pages.account.bank.choose");
  const channels = useContent<Record<(typeof CHANNELS)[number], string>>("pages.account.reminders.channels");
  const picked = BANKS.find((b) => b.code === bank);
  const payload = picked && account ? vietQrPayload({ bin: picked.bin, account }) : null;

  const save = async (panel: "bank" | "reminders", next: Profile) => {
    setStatus({ panel, ok: await saveAccountProfile(panel, next) });
  };
  const saveBank = () => save("bank", { ...profile, bank, account, holder: holder.trim() });
  const saveReminders = () => save("reminders", { ...profile, channel, dayBefore: day, hourBefore: hour });

  return (
    <div className="mt-12 grid grid-cols-[minmax(0,1fr)] items-stretch gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <div className={`${panel} flex flex-col p-6 sm:p-8`}>
        <T k="pages.account.bank.title" as="h2" className="text-xl font-semibold" />
        <T k="pages.account.bank.text" as="p" className="mt-2 max-w-[52ch] text-ink-soft" />
        <div className="mt-6 grid gap-5 sm:grid-cols-[minmax(0,1fr)_200px]">
          <div className="flex flex-col gap-5">
            <div>
              <label htmlFor="bank-name" className={fieldLabel}><T k="pages.account.bank.bank" /></label>
              <Select id="bank-name" value={bank} onChange={setBank} placeholder={choose} options={BANKS.map((b) => ({ value: b.code, label: b.name }))} />
            </div>
            <div>
              <label htmlFor="bank-account" className={fieldLabel}><T k="pages.account.bank.account" /></label>
              <input id="bank-account" inputMode="numeric" autoComplete="off" maxLength={20} value={account} onChange={(e) => setAccount(e.target.value.replace(/\D/g, ""))} className={`${field} tabular-nums`} />
            </div>
            <div>
              <label htmlFor="bank-holder" className={fieldLabel}><T k="pages.account.bank.holder" /></label>
              <input id="bank-holder" maxLength={60} autoComplete="off" value={holder} onChange={(e) => setHolder(e.target.value)} className={field} />
            </div>
            <div className="flex items-center gap-4">
              <button type="button" data-testid="save-bank" onClick={saveBank} className={btnPrimary}><T k="pages.account.bank.save" /></button>
              {status?.panel === "bank" && <SaveNote ok={status.ok} saved="pages.account.bank.saved" />}
            </div>
          </div>
          <div className="hidden sm:block">
            <T k="pages.account.bank.preview" as="p" className="mb-3 text-center text-sm font-medium text-ink-soft" />
            <QrCard payload={payload} name={holder} amount={0} preview testId="bank-preview" />
          </div>
        </div>
      </div>
      <div className={`${panel} flex flex-col p-6 sm:p-8`}>
        <T k="pages.account.reminders.title" as="h2" className="text-xl font-semibold" />
        <T k="pages.account.reminders.text" as="p" className="mt-2 text-ink-soft" />
        <p className={`${fieldLabel} mt-6`}><T k="pages.account.reminders.channel" /></p>
        <div role="radiogroup" className="flex gap-2">
          {CHANNELS.map((c) => <button key={c} type="button" role="radio" aria-checked={channel === c} onClick={() => setChannel(c)} className={`${chip} ${channel === c ? chipOn : ""}`}>{c === "zalo" ? <SocialIcon network="zalo" size={14} /> : <Icon name="mail" size={14} />}{channels[c]}</button>)}
        </div>
        <div className="mt-6 flex flex-wrap gap-2">
          <button type="button" aria-pressed={day} onClick={() => setDay(!day)} className={`${chip} ${day ? chipOn : ""}`}><T k="pages.account.reminders.dayBefore" /></button>
          <button type="button" aria-pressed={hour} onClick={() => setHour(!hour)} className={`${chip} ${hour ? chipOn : ""}`}><T k="pages.account.reminders.hourBefore" /></button>
        </div>
        <div className="mt-auto flex items-center gap-4 pt-8">
          <button type="button" onClick={saveReminders} className={btnPrimary}><T k="pages.account.reminders.save" /></button>
          {status?.panel === "reminders" && <SaveNote ok={status.ok} saved="pages.account.reminders.saved" />}
        </div>
      </div>
    </div>
  );
}
