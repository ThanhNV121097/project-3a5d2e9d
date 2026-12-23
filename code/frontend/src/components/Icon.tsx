import {
  AlertCircle, ArrowRight, ArrowUpDown, ArrowUpRight, Award, Banknote, Bell, Calendar, Camera, Car, Check, ChevronDown,
  ChevronLeft, ChevronRight, CircleCheck, Clock, CreditCard, Download, ExternalLink, Eye, Filter, Gift, Globe, Heart,
  Home, Image, Info, LayoutGrid, Leaf, List, Lock, LogOut, Mail, MapPin, Menu, MessageCircle, Minus, Moon,
  MoreHorizontal, Package,
  Percent, Phone, Play, Plus, QrCode, Quote, Recycle, RotateCcw, Search, Share2, ShieldCheck, ShoppingBag, ShoppingCart,
  SlidersHorizontal, Sparkles, Star, Store, Sun, Tag, Trash2, Truck, User, Users, Utensils, Wallet, Wifi, X, Zap,
  Boxes, CalendarCheck, ChartColumn, Copy, FileText, Folder, Images, Inbox, LayoutDashboard, LogIn, Navigation, Newspaper,
  Pencil, Printer, Receipt, RefreshCw, Save, Send, Settings, TicketPercent, TrendingUp, Upload,
  type LucideIcon,
} from "lucide-react";

/**
 * Every icon the design uses, by what it means. One set (lucide-react) at one
 * stroke, so a phone beside an address and a cart in the header are drawn by
 * the same hand. Add to the map rather than importing an icon elsewhere: the
 * meaning is the name, so "shipping" is a truck on every page.
 */
const ICONS = {
  // navigation and controls
  menu: Menu, close: X, search: Search, back: ChevronLeft, next: ChevronRight, expand: ChevronDown,
  arrow: ArrowRight, "arrow-out": ArrowUpRight, external: ExternalLink, home: Home, share: Share2,
  // account and shop
  cart: ShoppingCart, bag: ShoppingBag, account: User, wishlist: Heart, logout: LogOut, lock: Lock,
  plus: Plus, minus: Minus, remove: Trash2, filter: Filter, sort: ArrowUpDown, settings: SlidersHorizontal,
  grid: LayoutGrid, list: List, view: Eye, download: Download, tag: Tag, sale: Percent, gift: Gift, package: Package,
  // The actions on a row, behind one button. It used to be `settings`, which
  // is a sliders glyph and reads as "filter this" on the one control that
  // deletes things.
  more: MoreHorizontal,
  // promises
  shipping: Truck, returns: RotateCcw, secure: ShieldCheck, card: CreditCard, cash: Banknote, wallet: Wallet, qr: QrCode,
  quality: Award, fresh: Leaf, eco: Recycle, new: Sparkles, fast: Zap,
  // contact and place
  phone: Phone, mail: Mail, address: MapPin, hours: Clock, date: Calendar, chat: MessageCircle, store: Store,
  web: Globe, parking: Car, wifi: Wifi, food: Utensils, people: Users, notify: Bell,
  // status and content
  check: Check, done: CircleCheck, info: Info, alert: AlertCircle, star: Star, quote: Quote, play: Play,
  image: Image, photo: Camera,
  // actions
  edit: Pencil, save: Save, upload: Upload, copy: Copy, print: Printer, refresh: RefreshCw, send: Send, login: LogIn,
  directions: Navigation,
  // the management area's sections
  dashboard: LayoutDashboard, orders: Receipt, inventory: Boxes, bookings: CalendarCheck, inbox: Inbox, posts: Newspaper,
  folder: Folder, pages: FileText, media: Images, discount: TicketPercent, reports: ChartColumn, growth: TrendingUp,
  cog: Settings,
  // theme
  light: Sun, dark: Moon,
} satisfies Record<string, LucideIcon>;

export type IconName = keyof typeof ICONS;

/**
 * WHATEVER CAN CARRY AN ICON CARRIES ONE, WITHOUT ANYBODY CHOOSING IT.
 *
 * The owner's rule (2026-12-09). The words of a control or a menu line already
 * say what it means, so the icon is read off them: "Save changes" is a save,
 * "Orders" a receipt, "Call us" a phone. Whole words, case and accents
 * ignored, the first word that names something winning — "Add product" is a
 * plus, not a package. Undefined when no word does: a guess is worse than no
 * icon. DashboardLayout's menu and the management area's Button use it, and
 * the walk reports a public control whose words name one and that carries
 * none (icon-missing).
 */
export function iconFor(words: string): IconName | undefined {
  const folded = words.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
  // Two words that are one meaning, and whose first word alone means nothing.
  if (/\b(sign|log) ?out\b/.test(folded)) return "logout";
  if (/\b(sign|log) ?in\b/.test(folded)) return "login";
  for (const word of folded.split(/[^a-z0-9]+/)) {
    const hit = WORDS[word];
    if (hit) return hit;
  }
  return undefined;
}

// A word → its icon. Verbs first in a phrase win because the phrase is read in
// order; nouns name the management area's sections. "menu" is not here: on a
// public header it is the hamburger, on a restaurant's management area it is
// the food, and the words cannot say which.
const WORDS: Record<string, IconName> = {
  add: "plus", new: "plus", create: "plus",
  save: "save", update: "save",
  delete: "remove", remove: "remove",
  edit: "edit", rename: "edit",
  export: "download", download: "download", import: "upload", upload: "upload",
  search: "search", find: "search", filter: "filter", filters: "filter", sort: "sort",
  print: "print", refresh: "refresh", reload: "refresh", copy: "copy", duplicate: "copy", share: "share",
  send: "send", submit: "send", subscribe: "mail",
  signin: "login", login: "login", logout: "logout", signout: "logout",
  close: "close", cancel: "close",
  preview: "view", view: "view",
  back: "back", previous: "back", next: "next", continue: "next",
  call: "phone", phone: "phone", hotline: "phone", email: "mail", mail: "mail", contact: "mail",
  chat: "chat", message: "chat", messages: "inbox", inbox: "inbox", enquiries: "inbox",
  directions: "directions", map: "address", address: "address", location: "address", locations: "address",
  visit: "address", hours: "hours",
  cart: "cart", basket: "cart", bag: "bag", checkout: "card", pay: "card", payments: "card", payment: "card",
  account: "account", profile: "account", wishlist: "wishlist", favourites: "wishlist", favorites: "wishlist",
  overview: "dashboard", dashboard: "dashboard", home: "home",
  orders: "orders", order: "orders", invoices: "orders", receipts: "orders",
  products: "package", product: "package", items: "package", catalogue: "package", catalog: "package",
  stock: "inventory", inventory: "inventory",
  categories: "folder", category: "folder", departments: "folder", collections: "folder", kinds: "folder",
  customers: "people", members: "people", team: "people", staff: "people", users: "people",
  bookings: "bookings", booking: "bookings", reservations: "bookings", appointments: "bookings", book: "bookings",
  schedule: "date", calendar: "date", events: "date",
  posts: "posts", blog: "posts", articles: "posts", news: "posts",
  pages: "pages", content: "pages",
  media: "media", photos: "media", gallery: "media", pictures: "media",
  reviews: "star", testimonials: "quote",
  discounts: "discount", coupons: "discount", promotions: "discount", offers: "sale",
  reports: "reports", analytics: "reports", statistics: "reports", sales: "growth",
  shipping: "shipping", delivery: "shipping", returns: "returns",
  settings: "cog", preferences: "cog",
  notifications: "notify",
};

/**
 * <Icon name="phone" />. Decorative by default (beside words that say the
 * same); give it a label when it stands alone, as an icon button's does.
 *
 * Always its own size: width and height are set from `size` and it never
 * shrinks (`shrink-0`), so beside a long address or a wrapping line in a
 * footer column the icon stays a full icon instead of a squeezed sliver.
 * Change the size with `size`, not a class.
 */
export default function Icon({ name, size = 20, label, className = "" }: { name: IconName; size?: number; label?: string; className?: string }) {
  const Glyph = ICONS[name];
  return (
    <Glyph
      size={size}
      strokeWidth={1.75}
      width={size}
      height={size}
      className={`shrink-0 ${className}`}
      aria-hidden={label ? undefined : true}
      aria-label={label}
      role={label ? "img" : undefined}
    />
  );
}
