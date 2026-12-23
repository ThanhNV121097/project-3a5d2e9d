import { describe, expect, it } from "vitest";
import { cleanNote, crc16, vietQrPayload } from "../lib/vietqr";

describe("crc16", () => {
  it("matches the CCITT-FALSE check value", () => {
    expect(crc16("123456789")).toBe("29B1");
  });
});

describe("cleanNote", () => {
  it("drops diacritics and symbols and stops at 25 characters", () => {
    expect(cleanNote("Đồ uống — Hẻm 24!")).toBe("Do uong  Hem 24");
    expect(cleanNote("a".repeat(40))).toHaveLength(25);
  });
});

describe("vietQrPayload", () => {
  const payload = vietQrPayload({ bin: "970436", account: "0123456789", amount: 68000, note: "Chot Hem 24" });

  it("carries the bank, the account, the amount and the note", () => {
    expect(payload.startsWith("000201010212")).toBe(true);
    expect(payload).toContain("A000000727");
    expect(payload).toContain("0006970436");
    expect(payload).toContain("01100123456789");
    expect(payload).toContain("540568000");
    expect(payload).toContain("Chot Hem 24");
  });

  it("closes with a checksum that matches the rest", () => {
    expect(payload.slice(-4)).toBe(crc16(payload.slice(0, -4)));
  });

  it("is a static code (11) when no amount is given", () => {
    expect(vietQrPayload({ bin: "970436", account: "1" }).startsWith("000201010211")).toBe(true);
  });
});
