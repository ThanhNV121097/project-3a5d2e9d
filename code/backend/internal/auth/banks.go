package auth

import (
	"net/http"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
)

// Bank is one bank a VietQR transfer code can be drawn for.
type Bank struct {
	Code string `json:"code"`
	Name string `json:"name"`
	BIN  string `json:"bin"`
}

// banks is the one BIN table; the frontend's src/lib/vietqr.ts holds the same
// ten and a test keeps the two together. It changes only with a deploy.
var banks = []Bank{
	{Code: "VCB", Name: "Vietcombank", BIN: "970436"},
	{Code: "TCB", Name: "Techcombank", BIN: "970407"},
	{Code: "MB", Name: "MB Bank", BIN: "970422"},
	{Code: "ACB", Name: "ACB", BIN: "970416"},
	{Code: "VPB", Name: "VPBank", BIN: "970432"},
	{Code: "BIDV", Name: "BIDV", BIN: "970418"},
	{Code: "CTG", Name: "VietinBank", BIN: "970415"},
	{Code: "TPB", Name: "TPBank", BIN: "970423"},
	{Code: "STB", Name: "Sacombank", BIN: "970403"},
	{Code: "VIB", Name: "VIB", BIN: "970441"},
}

// BankByCode finds a bank by its code.
func BankByCode(code string) (Bank, bool) {
	for _, b := range banks {
		if b.Code == code {
			return b, true
		}
	}
	return Bank{}, false
}

func listBanks(w http.ResponseWriter, _ *http.Request) {
	noStore(w)
	apikit.JSON(w, http.StatusOK, map[string][]Bank{"items": banks})
}
