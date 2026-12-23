/**
 * A VietQR transfer code: the EMVCo payload every Vietnamese banking app
 * reads (napas247 "QRIBFTTA" — an interbank transfer to an account number),
 * with the amount and a short note filled in. Nothing here talks to a bank;
 * it only writes the text that goes inside the QR.
 */
export interface Bank { code: string; name: string; bin: string }

export const BANKS: readonly Bank[] = [
  { code: "VCB", name: "Vietcombank", bin: "970436" },
  { code: "TCB", name: "Techcombank", bin: "970407" },
  { code: "MB", name: "MB Bank", bin: "970422" },
  { code: "ACB", name: "ACB", bin: "970416" },
  { code: "VPB", name: "VPBank", bin: "970432" },
  { code: "BIDV", name: "BIDV", bin: "970418" },
  { code: "CTG", name: "VietinBank", bin: "970415" },
  { code: "TPB", name: "TPBank", bin: "970423" },
  { code: "STB", name: "Sacombank", bin: "970403" },
  { code: "VIB", name: "VIB", bin: "970441" },
];

/** CRC-16/CCITT-FALSE, the checksum that closes an EMVCo payload. */
export function crc16(text: string): string {
  let crc = 0xffff;
  for (let i = 0; i < text.length; i += 1) {
    crc ^= text.charCodeAt(i) << 8;
    for (let bit = 0; bit < 8; bit += 1) {
      crc = crc & 0x8000 ? ((crc << 1) ^ 0x1021) & 0xffff : (crc << 1) & 0xffff;
    }
  }
  return crc.toString(16).toUpperCase().padStart(4, "0");
}

const field = (id: string, value: string) => `${id}${String(value.length).padStart(2, "0")}${value}`;

/** Banking apps accept plain letters, digits and spaces in the note, 25 at most. */
export function cleanNote(note: string): string {
  return note
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .replace(/đ/g, "d")
    .replace(/Đ/g, "D")
    .replace(/[^A-Za-z0-9 ]/g, "")
    .trim()
    .slice(0, 25);
}

export function vietQrPayload(o: { bin: string; account: string; amount?: number; note?: string }): string {
  const account = field("01", o.account.replace(/\s/g, ""));
  const bank = field("00", o.bin);
  const merchant = field("38", field("00", "A000000727") + field("01", bank + account) + field("02", "QRIBFTTA"));
  const amount = o.amount && o.amount > 0 ? field("54", String(Math.round(o.amount))) : "";
  const note = cleanNote(o.note ?? "");
  const extra = note ? field("62", field("08", note)) : "";
  const body = `000201${field("01", amount ? "12" : "11")}${merchant}5303704${amount}5802VN${extra}6304`;
  return body + crc16(body);
}
