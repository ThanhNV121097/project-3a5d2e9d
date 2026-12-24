package billing

import (
	"math/big"
	"sort"
)

// Pure arithmetic of the bill: no database and no HTTP, so the property test
// can run it thousands of times. Every product goes through math/big because
// two amounts of 10^12 overflow int64 and float64 loses digits above 2^53.

const (
	maxMoney = 999_999_999_999
	unit     = 1000
)

// Split modes.
const (
	modeOrders = "orders"
	modeEqual  = "equal"
	modeCustom = "custom"
)

// Member is one person of a meetup as the rule sees them, in list order.
type Member struct {
	Name    string
	Ordered *big.Int // Σ price × qty of their order lines
	Custom  int64    // what the organizer typed for them
	Paid    bool     // has_paid, as stored
}

// Money is what the panel holds.
type Money struct{ Bill, Ship, Discount, Tip int64 }

// Figures is everything the pages show, worked out from the people and the money.
type Figures struct {
	ToPay      int64
	Shares     []int64
	SharesSum  int64
	Gap        int64
	PayerIndex int
	Paid       []bool // the payer always counts as paid
	Collected  int64
	Unpaid     int
	Settles    bool
}

// ToPay is what the group has to pay: bill + delivery − discount + tip, never below 0.
// The bill is the sum of the orders while none is saved.
func ToPay(m Money, orderSum int64) int64 {
	bill := m.Bill
	if bill == 0 {
		bill = orderSum
	}
	return max(0, bill+m.Ship-m.Discount+m.Tip)
}

func ceilDiv(a, b *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(a, b, new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return q
}

// Compute works out every share by the rule of BILL-002 pt 5: each person but
// the payer is rounded up to the next 1.000 ₫, the payer takes what is left,
// and a negative left-over is given back by the others, 1.000 ₫ at a time,
// largest round-up first (ties: further down the list first).
func Compute(people []Member, m Money, mode string, payer int, orderSum int64) Figures {
	toPay := ToPay(m, orderSum)
	f := Figures{ToPay: toPay, PayerIndex: payer, Shares: make([]int64, len(people)), Paid: make([]bool, len(people))}
	switch {
	case len(people) == 0:
	case mode == modeCustom:
		copy(f.Shares, customShares(people))
	default:
		copy(f.Shares, even(people, toPay, mode == modeOrders, payer))
	}
	for i, s := range f.Shares {
		f.SharesSum += s
		f.Paid[i] = i == payer || people[i].Paid
		if f.Paid[i] {
			f.Collected += s
		} else {
			f.Unpaid++
		}
	}
	f.Gap = toPay - f.SharesSum
	f.Settles = len(people) > 0 && toPay > 0 && m.Bill > 0 && f.Gap == 0 && f.Unpaid == 0
	return f
}

func customShares(people []Member) []int64 {
	out := make([]int64, len(people))
	for i, p := range people {
		out[i] = p.Custom
	}
	return out
}

func even(people []Member, toPay int64, byOrders bool, payer int) []int64 {
	n := len(people)
	out := make([]int64, n)
	if n == 1 {
		out[0] = toPay
		return out
	}
	w := make([]*big.Int, n)
	total := new(big.Int)
	for i, p := range people {
		w[i] = big.NewInt(1)
		if byOrders && p.Ordered != nil {
			w[i] = p.Ordered
		}
		total.Add(total, w[i])
	}
	if total.Sign() == 0 {
		for i := range w {
			w[i] = big.NewInt(1)
		}
		total.SetInt64(int64(n))
	}
	pay := big.NewInt(toPay)
	step := big.NewInt(unit)
	denom := new(big.Int).Mul(total, step)
	round := make([]int64, n)
	key := make([]*big.Int, n)
	var others int64
	for i := range people {
		if i == payer {
			continue
		}
		num := new(big.Int).Mul(pay, w[i])
		round[i] = ceilDiv(num, denom).Int64() * unit
		others += round[i]
		// How far the round-up went past the exact share, scaled by the total weight.
		key[i] = new(big.Int).Sub(new(big.Int).Mul(big.NewInt(round[i]), total), num)
	}
	if others > toPay {
		order := make([]int, 0, n-1)
		for i := range people {
			if i != payer {
				order = append(order, i)
			}
		}
		sort.SliceStable(order, func(a, b int) bool {
			if c := key[order[a]].Cmp(key[order[b]]); c != 0 {
				return c > 0
			}
			return order[a] > order[b]
		})
		for others > toPay {
			moved := false
			for _, i := range order {
				if others <= toPay {
					break
				}
				if round[i] >= unit {
					round[i] -= unit
					others -= unit
					moved = true
				}
			}
			if !moved {
				break
			}
		}
	}
	copy(out, round)
	out[payer] = toPay - others
	return out
}

// PayerIndex is the person whose key equals the meetup's payer, else the first.
func PayerIndex(keys []string, payerKey string) int {
	for i, k := range keys {
		if k == payerKey {
			return i
		}
	}
	return 0
}
