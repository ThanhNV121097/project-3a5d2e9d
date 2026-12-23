import { useContent } from "../editable";

/**
 * Where the business is, as a Google map of the address in content.json
 * (contact.address) — no key needed. Nothing shows without an address.
 * Give it a height through className; it fills its width.
 *
 * The map is asked for the STREET ADDRESS ALONE, at street zoom. With the
 * site's name in the query Google matched other businesses of that name and
 * centred the map on them: run 5eb5dd01's tea shop on Hàng Bông was pinned to
 * other tea rooms across the city until its design turn found out. A map in
 * the first screen passes loading="eager"; lower down it waits, and the
 * walk's shots load it before they photograph the page.
 */
export default function MapEmbed({ className = "h-80", loading = "lazy" }: { className?: string; loading?: "lazy" | "eager" }) {
  const address = useContent("contact.address");
  if (!address) return null;
  const q = encodeURIComponent(address.trim());
  return (
    <iframe
      title={address}
      src={`https://www.google.com/maps?q=${q}&z=17&output=embed`}
      loading={loading}
      referrerPolicy="no-referrer-when-downgrade"
      className={`w-full rounded border-0 ${className}`}
    />
  );
}
