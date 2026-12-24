package billing

import (
	"math/big"
	"math/rand"
	"slices"
	"testing"
)

func group(n int, ordered ...int64) []Member {
	out := make([]Member, n)
	for i := range out {
		out[i] = Member{Ordered: big.NewInt(0)}
		if i < len(ordered) {
			out[i].Ordered = big.NewInt(ordered[i])
		}
	}
	return out
}

func shares(t *testing.T, people []Member, bill int64, mode string, payer int) []int64 {
	t.Helper()
	f := Compute(people, Money{Bill: bill}, mode, payer, 0)
	if f.SharesSum != f.ToPay || f.Gap != 0 {
		t.Fatalf("shares %v add up to %d, to pay %d", f.Shares, f.SharesSum, f.ToPay)
	}
	return f.Shares
}

func TestNormativeVectors(t *testing.T) {
	cases := []struct {
		name   string
		people []Member
		bill   int64
		mode   string
		payer  int
		want   []int64
	}{
		{"850.000 over four, equal", group(4), 850000, modeEqual, 0, []int64{211000, 213000, 213000, 213000}},
		{"by orders", group(2, 70000, 30000), 100000, modeOrders, 0, []int64{70000, 30000}},
		{"5.000 over four", group(4), 5000, modeEqual, 0, []int64{0, 2000, 2000, 1000}},
		{"1.000 over three", group(3), 1000, modeEqual, 0, []int64{0, 1000, 0}},
		{"100.500 over two", group(2), 100500, modeEqual, 0, []int64{49500, 51000}},
		{"nobody ordered behaves as equal", group(3), 600000, modeOrders, 1, []int64{200000, 200000, 200000}},
		{"nothing to pay", group(3), 0, modeEqual, 0, []int64{0, 0, 0}},
		{"one person", group(1), 123456, modeEqual, 0, []int64{123456}},
	}
	for _, c := range cases {
		if got := shares(t, c.people, c.bill, c.mode, c.payer); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestExtrasAreSharedByOrders(t *testing.T) {
	f := Compute(group(2, 30000, 90000), Money{Bill: 120000, Ship: 20000}, modeOrders, 0, 0)
	if f.ToPay != 140000 || f.Shares[1] != 105000 || f.Shares[0] != 35000 {
		t.Fatalf("got %v for %d", f.Shares, f.ToPay)
	}
}

func TestToPayIsNeverNegativeAndUsesOrdersWithoutABill(t *testing.T) {
	if got := ToPay(Money{Bill: 10000, Discount: 50000}, 0); got != 0 {
		t.Fatalf("got %d", got)
	}
	if got := ToPay(Money{Ship: 5000}, 115000); got != 120000 {
		t.Fatalf("got %d", got)
	}
}

func TestCustomKeepsWhatWasTypedAndReportsTheGap(t *testing.T) {
	p := group(2)
	p[0].Custom, p[1].Custom = 300000, 200000
	f := Compute(p, Money{Bill: 600000}, modeCustom, 0, 0)
	if f.Gap != 100000 || f.Settles {
		t.Fatalf("gap %d settles %v", f.Gap, f.Settles)
	}
	p[1].Custom = 350000
	if f := Compute(p, Money{Bill: 600000}, modeCustom, 0, 0); f.Gap != -50000 {
		t.Fatalf("gap %d", f.Gap)
	}
}

func TestSettleNeedsABillEverySharePaidAndNoGap(t *testing.T) {
	p := group(3)
	if Compute(p, Money{Bill: 90000}, modeEqual, 0, 0).Settles {
		t.Fatal("settled with two unpaid")
	}
	p[1].Paid, p[2].Paid = true, true
	f := Compute(p, Money{Bill: 90000}, modeEqual, 0, 0)
	if !f.Settles || f.Collected != 90000 || f.Unpaid != 0 {
		t.Fatalf("%+v", f)
	}
	if Compute(p, Money{}, modeEqual, 0, 90000).Settles {
		t.Fatal("settled with no saved bill")
	}
}

// Σ shares = what is to pay, none negative, for any amount and 1 to 30 people.
func TestPropertySharesAddUp(t *testing.T) {
	rng := rand.New(rand.NewSource(7)) //nolint:gosec // a fixed seed keeps the run repeatable; nothing here is secret
	for i := 0; i < 20000; i++ {
		n := 1 + rng.Intn(30)
		people := make([]Member, n)
		for j := range people {
			people[j].Ordered = big.NewInt(0)
			if rng.Intn(3) > 0 {
				people[j].Ordered = big.NewInt(rng.Int63n(maxMoney + 1))
			}
		}
		var bill int64
		switch rng.Intn(4) {
		case 0:
			bill = rng.Int63n(20000)
		case 1:
			bill = maxMoney - rng.Int63n(1000)
		default:
			bill = rng.Int63n(maxMoney + 1)
		}
		mode := modeEqual
		if rng.Intn(2) == 0 {
			mode = modeOrders
		}
		payer := rng.Intn(n)
		f := Compute(people, Money{Bill: bill}, mode, payer, 0)
		if f.SharesSum != bill {
			t.Fatalf("n=%d bill=%d mode=%s payer=%d: shares add up to %d", n, bill, mode, payer, f.SharesSum)
		}
		for j, s := range f.Shares {
			if s < 0 {
				t.Fatalf("n=%d bill=%d: share %d is %d", n, bill, j, s)
			}
		}
	}
}

func TestTieGivesBackFromFurtherDownTheList(t *testing.T) {
	f := Compute(group(4), Money{Bill: 5000}, modeEqual, 1, 0)
	if !slices.Equal(f.Shares, []int64{2000, 0, 2000, 1000}) {
		t.Fatalf("got %v", f.Shares)
	}
}
