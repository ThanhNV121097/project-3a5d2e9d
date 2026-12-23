import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { SplitHeading } from "../motion";
import { Picture } from "../picture";
import DrinkFeature from "../components/DrinkFeature";
import Eyebrow from "../components/Eyebrow";
import Grid from "../components/Grid";
import Icon, { type IconName } from "../components/Icon";
import SlotBars from "../components/SlotBars";
import Swoosh from "../components/Swoosh";
import VenueCard from "../components/VenueCard";
import { fromPrice } from "../lib/when";
import { btnOutline, btnPrimary } from "../lib/ui";
import type { MenuItem, Meetup, Venue } from "../lib/types";

interface Step { icon: IconName; title: string; text: string }

function Hero() {
  const facts = useContent<{ icon: IconName; text: string }[]>("hero.facts");
  return (
    <section className="relative">
      <Swoosh className="-right-20 bottom-0 hidden h-[340px] w-[660px] lg:block" />
      <div className="relative mx-auto grid max-w-page grid-cols-[minmax(0,1fr)] items-center gap-12 px-[var(--gutter)] pb-16 pt-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)] lg:gap-16 lg:pb-20 lg:pt-10">
        <div>
          <Eyebrow k="hero.eyebrow" />
          <SplitHeading k="hero.headline" as="h1" className="mt-6 max-w-[10.5em] text-[length:var(--size-h1)] leading-[1.2]" />
          <T k="hero.sub" as="p" className="mt-6 max-w-[40ch] text-ink-soft" />
          <Link to={useContent<string>("hero.cta.href")} data-magnetic="" data-testid="hero-cta" className={`${btnPrimary} mt-10`}>
            <T k="hero.cta.label" />
          </Link>
          <ul className="mt-14 flex flex-wrap gap-x-8 gap-y-3 text-sm text-ink-soft">
            {facts.map((f, i) => <li key={f.text} className="flex items-center gap-2"><Icon name={f.icon} size={16} className="text-accent" /><T k={`hero.facts.${i}.text`} /></li>)}
          </ul>
        </div>
        <DrinkFeature />
      </div>
    </section>
  );
}

function About() {
  const steps = useContent<Step[]>("about.steps");
  const alt = useContent<string>("about.alt");
  const venues = useCollection<Venue>("venues", { pageSize: 1 });
  const menu = useCollection<MenuItem>("menu_items", { pageSize: 1 });
  return (
    <section className="relative py-16 lg:py-24">
      <div className="mx-auto grid max-w-page grid-cols-[minmax(0,1fr)] items-center gap-12 px-[var(--gutter)] lg:grid-cols-[minmax(0,460px)_minmax(0,1fr)] lg:gap-20">
        <div className="relative aspect-square overflow-hidden rounded bg-(--tile) shadow-[var(--shadow-md)]">
          <Picture src="/images/about-table.webp" alt={alt} motion="parallax" sizes="(min-width: 1024px) 460px, 100vw" className="absolute inset-0 h-full w-full object-cover" />
        </div>
        <div>
          <Eyebrow k="about.eyebrow" />
          <T k="about.heading" as="h2" className="mt-6 text-[length:var(--size-h2)] leading-[1.2]" />
          <T k="about.text" as="p" className="mt-4 max-w-[52ch] text-ink-soft" />
          <ul className="mt-8 divide-y divide-line border-y border-line">
            {steps.map((s, i) => (
              <li key={s.title} className="flex items-start gap-4 py-4">
                <Icon name={s.icon} size={22} className="mt-0.5 text-accent" />
                <p className="min-w-0">
                  <T k={`about.steps.${i}.title`} className="font-semibold" />
                  <T k={`about.steps.${i}.text`} as="span" className="block text-ink-soft" />
                </p>
              </li>
            ))}
          </ul>
          <div className="mt-8 flex flex-wrap items-center gap-x-10 gap-y-6">
            <Link to={useContent<string>("about.cta.href")} className={btnOutline}><T k="about.cta.label" /></Link>
            <p className="flex gap-8 text-ink-soft">
              <span><span data-count="" className="mr-2 text-2xl font-semibold tabular-nums text-ink">{venues.total}</span><T k="about.figures.venues" /></span>
              <span><span data-count="" className="mr-2 text-2xl font-semibold tabular-nums text-ink">{menu.total}</span><T k="about.figures.drinks" /></span>
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}

function VenueRow() {
  const venues = useCollection<Venue>("venues", { pageSize: 4 });
  const menu = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  return (
    <section className="relative py-16 lg:py-24">
      <div className="mx-auto max-w-page px-[var(--gutter)]">
        <div className="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <Eyebrow k="venuesRow.eyebrow" />
            <T k="venuesRow.heading" as="h2" className="mt-6 text-[length:var(--size-h2)] leading-[1.2]" />
            <T k="venuesRow.text" as="p" className="mt-4 max-w-[52ch] text-ink-soft" />
          </div>
          <Link to="/venues" className={`${btnOutline} self-start`}>
            <T k="venuesRow.all" /> <Icon name="next" size={16} />
          </Link>
        </div>
        <Grid count={venues.items.length} max={4} phone={1} className="mt-12">
          {venues.items.map((v) => <VenueCard key={v.id} venue={v} from={fromPrice(menu.items, v.id)} />)}
        </Grid>
      </div>
    </section>
  );
}

function Band() {
  const meetup = useCollection<Meetup>("meetups", { where: { id: "m-sat" }, pageSize: 1 }).items[0];
  return (
    <section className="relative bg-(--accent-soft) py-16 lg:py-24">
      <div className="mx-auto grid max-w-page grid-cols-[minmax(0,1fr)] gap-12 px-[var(--gutter)] lg:grid-cols-2 lg:items-center lg:gap-20">
        <div>
          <Eyebrow k="band.eyebrow" />
          <T k="band.heading" as="h2" className="mt-6 text-[length:var(--size-h2)] leading-[1.2]" />
          <T k="band.text" as="p" className="mt-4 max-w-[48ch] text-ink-soft" />
          <Link to={useContent<string>("band.cta.href")} className={`${btnPrimary} mt-8`}><T k="band.cta.label" /></Link>
        </div>
        <div className="rounded bg-ground p-6 shadow-[var(--shadow-md)] sm:p-8">
          <p className="mb-6 text-sm font-semibold">{meetup?.title}</p>
          {meetup && <SlotBars meetupId={meetup.id} slots={meetup.slots} />}
        </div>
      </div>
    </section>
  );
}

export default function Home() {
  return (
    <>
      <Hero />
      <About />
      <VenueRow />
      <Band />
    </>
  );
}
