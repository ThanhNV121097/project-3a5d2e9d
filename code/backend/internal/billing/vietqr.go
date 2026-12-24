package billing

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The same algorithm as the browser's src/lib/vietqr.ts: an EMVCo payload for a
// NAPAS interbank transfer (A000000727, service QRIBFTTA), amount and note
// filled in, closed by CRC-16/CCITT-FALSE. The server builds it so a guest's
// answer carries a string and never the bank, the number or the holder.

// tlv writes one EMVCo field: id, two-digit length, value. Every value here is ASCII.
func tlv(id, value string) string { return fmt.Sprintf("%s%02d%s", id, len(value), value) }

func crc16(text string) string {
	crc := uint16(0xffff)
	for i := 0; i < len(text); i++ {
		crc ^= uint16(text[i]) << 8
		for bit := 0; bit < 8; bit++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}

// foldNote is the note banking apps accept: plain letters, digits and spaces, 25 at most.
func foldNote(title string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(title) {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case r == 'đ':
			r = 'd'
		case r == 'Đ':
			r = 'D'
		}
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == ' ' {
			b.WriteRune(r)
		}
	}
	s := strings.TrimSpace(b.String())
	if len(s) > 25 {
		s = s[:25]
	}
	return s
}

// payload is the text inside one person's transfer code. amount is above 0.
func payload(bin, account string, amount int64, title string) string {
	merchant := tlv("38", tlv("00", "A000000727")+tlv("01", tlv("00", bin)+tlv("01", account))+tlv("02", "QRIBFTTA"))
	extra := ""
	if note := foldNote(title); note != "" {
		extra = tlv("62", tlv("08", note))
	}
	body := "000201" + tlv("01", "12") + merchant + "5303704" + tlv("54", strconv.FormatInt(amount, 10)) + "5802VN" + extra + "6304"
	return body + crc16(body)
}
