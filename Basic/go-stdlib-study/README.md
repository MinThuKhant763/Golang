# Go Standard Library ကို voucher တစ်စောင်နဲ့ လေ့လာမယ်

Go ထည့်ထားရင် ဒီသင်ခန်းစာ ၅ ခုအတွက် တခြား package တင်စရာ မလိုပါဘူး။ ZIP ဖြည်ပြီး `go.mod` ရှိတဲ့ `go-stdlib-study` folder ထဲကနေ အောက်က command တွေကို တစ်ခုစီ run ပါ။

```sh
go version
go run ./01-print
go run ./02-clean-text
go run ./03-quantity
go run ./04-json
go run ./05-check-voucher ./05-check-voucher/voucher.json
```

## ၁။ ဈေးနှုန်းတွက်ပြီး ပြမယ်

`01-print/main.go` မှာ `:=` က variable အသစ် ဖန်တီးပြီး တန်ဖိုးသတ်မှတ်ပေးတယ်။ `fmt.Println` က စာရိုက်ပြီး နောက်တစ်ကြောင်းဆင်းပေးတယ်။ `fmt.Printf` မှာ `%d` နေရာကို ကိန်းပြည့်နဲ့ အစားထိုးပြီး `\n` က နောက်တစ်ကြောင်း ဆင်းပေးတယ်။

```text
Notebook
3 × 1200 = 3600 MMK
```

**စမ်းကြည့်ပါ။** Quantity ကို 4 ပြောင်းပြီး run ရင် 4800 MMK ထွက်ရမယ်။

## ၂။ ဆိုင်အမည်ထဲက space တွေကို ညှိမယ်

`strings.Fields` က whitespace တွေကြားက စကားလုံးတွေကို ခွဲထုတ်ပေးတယ်။ `strings.Join(words, " ")` က စကားလုံးတွေကြားမှာ space တစ်ခုစီထားပြီး ပြန်ဆက်ပေးတယ်။ `%q` နဲ့ထုတ်ထားလို့ ရှေ့ဆုံးနဲ့ နောက်ဆုံးက space တွေကို မြင်နိုင်တယ်။

```text
Before: "  Mandalay   Coffee Shop  "
After:  "Mandalay Coffee Shop"
```

**စမ်းကြည့်ပါ။** Separator ကို `"-"` ပြောင်းရင် `Mandalay-Coffee-Shop` ရမယ်။

## ၃။ စာသားကို ကိန်းပြည့်ပြောင်းမယ်

`strings.TrimSpace` နဲ့ အစွန်းနှစ်ဖက်က whitespace ကို ဖယ်ပြီး `strconv.Atoi` နဲ့ ကိန်းပြည့်ပြောင်းတယ်။ Go မှာ `nil` က ဒီနေရာမှာ error မရှိတာကို ဆိုလိုတယ်။ ပြောင်းလို့မရရင် `continue` နဲ့ လက်ရှိ input ကိုကျော်ပြီး နောက်တစ်ခုကို စစ်တယ်။ ကိန်းပြည့်ဖြစ်ပေမဲ့ 0 နဲ့ အနုတ်တန်ဖိုးတွေကို အရေအတွက်အဖြစ် လက်မခံဖို့ ဒုတိယအဆင့်မှာ စစ်တယ်။

```text
3 × 1200 = 3600 MMK
"3 pcs" → enter a whole number
"0" → quantity must be positive
```

**စမ်းကြည့်ပါ။** Input စာရင်းထဲမှာ `"-2"` နဲ့ `" 5 "` ထည့်ပါ။ ဘယ် input က စုစုပေါင်း 6000 ထွက်မလဲ။

## ၄။ JSON ထဲက ပစ္စည်းတစ်ခုကို ဖတ်မယ်

`Item` ဆိုတဲ့ `struct` မှာ ပစ္စည်းအမည်၊ အရေအတွက်နဲ့ တစ်ခုဈေးကို စုထားတယ်။ `json:"unit_price"` ဆိုတဲ့ tag က JSON ထဲက key ကို Go ရဲ့ `UnitPrice` field နဲ့ ချိတ်ပေးတယ်။ `json.Unmarshal(data, &item)` မှာ `&item` ပေးထားလို့ ဖတ်ရတဲ့တန်ဖိုးတွေကို `item` ထဲမှာ ဖြည့်ပေးနိုင်တယ်။

```text
Tea: 2100 MMK
```

**စမ်းကြည့်ပါ။** JSON ထဲက quantity ကို 5 ပြောင်းရင် 3500 MMK ရမယ်။ နောက်တစ်ခါ quantity ကို `"five"` လို့ ပြောင်းပြီး error ကို ဖတ်ကြည့်ပါ။

## ၅။ Voucher စုစုပေါင်းကို စစ်မယ်

`os.Args[1]` က command မှာ ကိုယ်ပေးလိုက်တဲ့ ဖိုင်လမ်းကြောင်းပါ။ `os.ReadFile` နဲ့ ဖိုင်ကိုဖတ်ပြီး `json.Unmarshal` နဲ့ voucher အဖြစ် ပြောင်းတယ်။ `range` နဲ့ ပစ္စည်းတစ်ခုချင်းစီရဲ့ အရေအတွက်နဲ့ ဈေးနှုန်းကို မြှောက်ပြီး စုတယ်။ နောက်ဆုံး ဖိုင်ထဲက `printed_total` နဲ့ တိုက်စစ်တယ်။ ဒီလေ့ကျင့်ခန်းမှာ JSON နမူနာထဲကလို အရေအတွက်နဲ့ ဈေးနှုန်းကို ကိန်းပြည့်နဲ့ ပေးထားတယ်။

```text
Notebook: 3600 MMK
Pen: 1000 MMK
Calculated: 4600 MMK
Printed: 4600 MMK
MATCH
```

**စမ်းကြည့်ပါ။** `voucher.json` ရဲ့ `printed_total` ကို 4500 ပြောင်းပြီး ပြန် run ပါ။ တွက်ရတဲ့ 4600 နဲ့ ရိုက်ထားတဲ့ 4500 ကွာနေလို့ `MISMATCH` တွေ့ရမယ်။ ကိုယ်တိုင်ထပ်ရေးဖို့ ကွာဟချက် ဘယ်နှကျပ်ရှိလဲဆိုတာ ပြပေးပါ။

## Documentation ဖတ်နည်း

[Go Standard Library](https://pkg.go.dev/std) ရဲ့ Directories ထဲမှာ package ရွေးပါ။ Path က import လုပ်ရမယ့်အမည်၊ Synopsis က သူ့အလုပ်အကျဉ်းချုပ်ပါ။ ဥပမာ [strconv.Atoi](https://pkg.go.dev/strconv#Atoi) ကိုဖွင့်ပြီး `func Atoi(s string) (int, error)` ကိုကြည့်ပါ။ Input တစ်ခုက string၊ ပြန်ရတာက int နဲ့ error ပါ။ Function အောက်က Example ကို ဖတ်ပြီး ကိုယ်စမ်းချင်တဲ့ input နဲ့ ပြောင်းကြည့်ပါ။

Terminal ကနေလည်း ကိုယ့်စက်မှာ တင်ထားတဲ့ Go version အတွက် documentation ကို ဖတ်နိုင်တယ်။

```sh
go doc fmt.Printf
go doc strings.Fields
go doc strconv.Atoi
go doc encoding/json.Unmarshal
```
