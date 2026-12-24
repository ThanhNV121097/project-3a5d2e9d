package billing

import (
	"strings"
	"testing"
)

func TestCRC16CheckValue(t *testing.T) {
	if got := crc16("123456789"); got != "29B1" {
		t.Fatalf("got %s", got)
	}
}

func TestFoldNote(t *testing.T) {
	cases := map[string]string{
		"Cà phê sáng thứ Bảy":                       "Ca phe sang thu Bay",
		"Đi uống Đồ!":                               "Di uong Do",
		"  ***  ":                                   "",
		"Saturday catch-up with the whole old crew": "Saturday catchup with the",
	}
	for in, want := range cases {
		if got := foldNote(in); got != want {
			t.Errorf("foldNote(%q) = %q, want %q", in, got, want)
		}
	}
}

// The string the browser's vietQrPayload makes from the same inputs (src/test/vietqr-shared-vector.test.ts
// pins it on that side); the two must never drift.
func TestPayloadIsTheBrowsersString(t *testing.T) {
	const want = "00020101021238540010A00000072701240006970436011001234567890208QRIBFTTA530370454062130005802VN62230819Ca phe sang thu Bay63040F17"
	if got := payload("970436", "0123456789", 213000, "Cà phê sáng thứ Bảy"); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestPayloadShape(t *testing.T) {
	p := payload("970436", "0123456789", 213000, "Cà phê sáng thứ Bảy")
	body, sum := p[:len(p)-4], p[len(p)-4:]
	if sum != crc16(body) {
		t.Fatalf("checksum %s does not close %s", sum, body)
	}
	for _, want := range []string{"000201", "010212", "0010A000000727", "0006970436", "01100123456789", "0208QRIBFTTA", "5303704", "6213000", "5802VN", "62230819Ca phe sang thu Bay", "6304"} {
		if !strings.Contains(p, want) {
			t.Errorf("payload lacks %q: %s", want, p)
		}
	}
}

func TestPayloadWithoutANoteLeavesOutTag62(t *testing.T) {
	p := payload("970436", "0123456789", 1000, "***")
	if strings.Contains(p, "5802VN62") {
		t.Fatalf("tag 62 present: %s", p)
	}
}
