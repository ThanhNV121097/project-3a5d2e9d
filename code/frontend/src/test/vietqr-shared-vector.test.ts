import { describe, expect, it } from "vitest";
import { crc16, vietQrPayload } from "../lib/vietqr";

// The server builds a guest's payload (internal/billing/vietqr.go) and pins the same string in its own test:
// the two sides must never drift.
describe("the transfer code the server and the browser both build", () => {
  it("closes with the CRC-16/CCITT-FALSE check value", () => {
    expect(crc16("123456789")).toBe("29B1");
  });

  it("is the shared vector", () => {
    const text = vietQrPayload({ bin: "970436", account: "0123456789", amount: 213000, note: "Cà phê sáng thứ Bảy" });
    expect(text).toBe("00020101021238540010A00000072701240006970436011001234567890208QRIBFTTA530370454062130005802VN62230819Ca phe sang thu Bay63040F17");
  });
});
