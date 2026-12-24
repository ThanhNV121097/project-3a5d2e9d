// Package data serves the six collections of src/data/schema.json — drinks,
// venues, menu_items, meetups, responses, orders — from the database: one
// paged, searchable list and one-record route per collection, the owner's
// writes, the two public adds, and the picture upload.
//
// Identifiers in a statement (table, column, join, order) come only from the
// allow-list below, which is the schema written as Go; every value is a $n
// argument.
package data

import "strings"

type ftype int

const (
	tText ftype = iota // text, longtext, image, closed set
	tInt               // number, price (whole VND)
	tTime              // a moment
	tList              // a list of strings
	tRef               // the id of a record of another collection
)

const maxMoney = 999999999999

// field is one schema field: its API name and where it lives.
type field struct {
	Name string
	Type ftype
	// Col is the SQL expression the field is read, filtered and sorted by. A
	// list with no Col is a child table, read separately.
	Col      string
	Max      int // text: most characters; list: most items
	ItemMax  int // list: most characters in one item
	Lo, Hi   int64
	Options  []string
	IntSet   []int64
	Default  string
	DefInt   int64
	Required bool
	Readonly bool
	Private  bool // read only under the rule of DATA-003 pt 4
	Computed bool // worked out on read, never written, never filtered
	NoSearch bool // left out of the default `q` fields
	Ref      string
}

func text(name, col string, max int) field { return field{Name: name, Type: tText, Col: col, Max: max} }
func money(name, col string) field {
	return field{Name: name, Type: tInt, Col: col, Lo: 0, Hi: maxMoney}
}
func count(name, col string, lo, hi int64) field {
	return field{Name: name, Type: tInt, Col: col, Lo: lo, Hi: hi}
}
func moment(name, col string) field { return field{Name: name, Type: tTime, Col: col} }
func ref(name, col, to string) field {
	return field{Name: name, Type: tRef, Col: col, Ref: to}
}
func list(name, col string, max, item int) field {
	return field{Name: name, Type: tList, Col: col, Max: max, ItemMax: item}
}

func (f field) req() field                { f.Required = true; return f }
func (f field) ro() field                 { f.Readonly = true; return f }
func (f field) priv() field               { f.Private = true; return f }
func (f field) nosearch() field           { f.NoSearch = true; return f }
func (f field) one(opts ...string) field  { f.Options = opts; return f }
func (f field) def(v string) field        { f.Default = v; return f }
func (f field) set(v ...int64) field      { f.IntSet = v; return f }
func (f field) defInt(v int64) field      { f.DefInt = v; return f }

// writeCol is the column a simple field is written to, or "" when it is not
// one (a list child, a name read through the person row, a computed value).
func (f field) writeCol() string {
	if f.Computed || f.Readonly || f.Type == tList || !strings.HasPrefix(f.Col, "t.") {
		return ""
	}
	return strings.TrimPrefix(f.Col, "t.")
}

// selectExpr is what the list statement selects for the field; "" for a list
// child, which is loaded by its own statement.
func (f field) selectExpr() string {
	switch {
	case f.Col == "":
		return ""
	case f.Computed:
		return f.Col + "::bigint"
	case f.Type == tList:
		return "to_jsonb(" + f.Col + ")"
	case f.Type == tInt:
		return f.Col + "::bigint"
	}
	return f.Col
}

// collection is one table (with its joins) and its fields.
type collection struct {
	Name   string
	Table  string
	From   string
	Meta   string // four columns: source, picture status, organizer account, person
	Fields []field
}

func (c *collection) field(name string) *field {
	for i := range c.Fields {
		if c.Fields[i].Name == name {
			return &c.Fields[i]
		}
	}
	return nil
}

var (
	venueKinds = []string{"Specialty coffee", "Street stall", "Rooftop", "Tea house", "Work café"}
	drinkKinds = []string{"coffee", "tea", "milk tea", "juice and smoothie", "soda"}
)

func idField() field { return text("id", "t.id", 0).ro() }

var collections = map[string]*collection{
	"venues": {
		Name: "venues", Table: "venues", From: "venues t", Meta: "t.source, t.picture_status, '', ''",
		Fields: []field{
			idField(),
			text("name", "t.name", 28).req(),
			text("area", "t.area", 40),
			text("kind", "t.kind", 0).one(venueKinds...),
			text("tagline", "t.tagline", 80),
			text("blurb", "t.blurb", 300),
			list("good_for", "t.good_for", 10, 40),
			count("group_max", "t.group_max", 0, 100000),
			count("seats", "t.seats", 0, 100000),
			text("image", "t.image", 500).nosearch(),
			text("image_back", "t.image_back", 500).nosearch(),
			moment("updated_at", "t.updated_at").ro(),
			text("_picture", "t.picture_status", 20).priv().nosearch(),
			{Name: "drinks_from", Type: tInt, Computed: true, Readonly: true,
				Col: "COALESCE((SELECT MIN(mi.price) FROM menu_items mi WHERE mi.venue_id = t.id), 0)"},
		},
	},
	"menu_items": {
		Name: "menu_items", Table: "menu_items", From: "menu_items t", Meta: "t.source, '', '', ''",
		Fields: []field{
			idField(),
			ref("venue", "t.venue_id", "venues").req(),
			text("name", "t.name", 80).req(),
			text("note", "t.note", 120),
			text("kind", "t.kind", 0).one(drinkKinds...),
			money("price", "t.price"),
			money("size_up", "t.size_up"),
			moment("updated_at", "t.updated_at").ro(),
		},
	},
	"drinks": {
		Name: "drinks", Table: "drinks", From: "drinks t", Meta: "t.source, t.picture_status, '', ''",
		Fields: []field{
			idField(),
			text("name", "t.name", 24).req(),
			text("note", "t.note", 120),
			text("kind", "t.kind", 0).one(drinkKinds...),
			money("price", "t.price"),
			text("image", "t.image", 500).nosearch(),
			moment("updated_at", "t.updated_at").ro(),
			text("_picture", "t.picture_status", 20).priv().nosearch(),
		},
	},
	"meetups": {
		Name: "meetups", Table: "meetups", From: "meetups t", Meta: "t.source, '', COALESCE(t.account_id::text, ''), ''",
		Fields: []field{
			idField(),
			text("title", "t.title", 80).req(),
			text("code", "t.code", 20).ro(),
			text("description", "t.description", 300),
			text("organizer", "t.organizer", 60),
			text("status", "t.status", 0).one("polling", "scheduled", "orders-locked", "settled").def("polling"),
			list("slots", "", 10, 40),
			moment("final_slot", "t.final_slot"),
			moment("orders_locked_at", "t.orders_locked_at").ro(),
			ref("venue", "t.venue_id", "venues"),
			list("candidate_venues", "", 3, 80),
			list("people", "", 60, 60),
			text("payer", "t.payer", 60),
			money("bill_total", "t.bill_total").priv(),
			money("ship", "t.ship").priv(),
			money("discount", "t.discount").priv(),
			money("tip", "t.tip").priv(),
			text("split_mode", "t.split_mode", 0).one("orders", "equal", "custom").def("orders").priv(),
			list("paid", "", 60, 60).priv(),
			text("reminder_channel", "t.reminder_channel", 0).one("email", "zalo").def("email").priv(),
			moment("updated_at", "t.updated_at").ro(),
		},
	},
	"responses": {
		Name: "responses", Table: "responses",
		From: "responses t JOIN meetup_people p ON p.id = t.person_id JOIN meetups m ON m.id = t.meetup_id",
		Meta: "t.source, '', COALESCE(m.account_id::text, ''), t.person_id::text",
		Fields: []field{
			idField(),
			ref("meetup", "t.meetup_id", "meetups").req(),
			text("name", "p.name", 30).req(),
			list("free_slots", "", 10, 40),
			text("area", "t.area", 60),
			text("budget", "t.budget", 0).one("under-40", "40-60", "60-90", "over-90"),
			text("favourite", "t.favourite", 80),
			text("dietary", "t.dietary", 120).priv(),
			text("rsvp", "t.rsvp", 0).one("going", "not-going", "pending").def("pending"),
			moment("updated_at", "t.updated_at").ro(),
		},
	},
	"orders": {
		Name: "orders", Table: "orders",
		From: "orders t JOIN meetup_people p ON p.id = t.person_id JOIN meetups m ON m.id = t.meetup_id",
		Meta: "t.source, '', COALESCE(m.account_id::text, ''), t.person_id::text",
		Fields: []field{
			idField(),
			ref("meetup", "t.meetup_id", "meetups").req(),
			text("person", "p.name", 30).req(),
			ref("item", "t.menu_item_id", "menu_items").req(),
			text("size", "t.size", 0).one("M", "L").def("M"),
			count("sugar", "t.sugar", 0, 100).set(0, 30, 50, 70, 100).defInt(50),
			text("ice", "t.ice", 0).one("none", "less", "regular", "hot").def("regular"),
			text("note", "t.note", 50),
			count("qty", "t.qty", 1, 20).defInt(1),
			money("price", "t.price").ro(),
			moment("updated_at", "t.updated_at").ro(),
		},
	},
}

// scalars are the fields the list statement selects, in order.
func (c *collection) scalars() []field {
	out := make([]field, 0, len(c.Fields))
	for _, f := range c.Fields {
		if f.Col != "" {
			out = append(out, f)
		}
	}
	return out
}

// accents folds the letters Vietnamese is written with (and a few Latin ones)
// to ASCII, the way the database's chot_unaccent does, for the invite code.
var accents = func() *strings.Replacer {
	groups := []struct{ from, to string }{
		{"àáảãạăằắẳẵặâầấẩẫậ", "a"}, {"èéẻẽẹêềếểễệ", "e"}, {"ìíỉĩị", "i"},
		{"òóỏõọôồốổỗộơờớởỡợ", "o"}, {"ùúủũụưừứửữự", "u"}, {"ỳýỷỹỵ", "y"}, {"đ", "d"},
	}
	var pairs []string
	for _, g := range groups {
		for _, r := range g.from {
			pairs = append(pairs, string(r), g.to)
		}
	}
	return strings.NewReplacer(pairs...)
}()

// fold is s lower-cased with its accents removed.
func fold(s string) string { return accents.Replace(strings.ToLower(s)) }
