package models

type OrderCurrency string

const (
	OrderCurrencyBTC OrderCurrency = "BTC"
	OrderCurrencyUSD OrderCurrency = "USD"
	OrderCurrencyEUR OrderCurrency = "EUR"
	OrderCurrencyCAD OrderCurrency = "CAD"
	OrderCurrencyGBP OrderCurrency = "GBP"
	OrderCurrencyAUD OrderCurrency = "AUD"
	OrderCurrencyNZD OrderCurrency = "NZD"
	OrderCurrencyPYG OrderCurrency = "PYG" // Paraguayan guaraní: no minor unit, amounts are whole guaraníes
	OrderCurrencyMXN OrderCurrency = "MXN"
)

// FiatCurrency describes a fiat currency Satlantis can price and charge in.
type FiatCurrency struct {
	Code   OrderCurrency
	Symbol string
	// MinorUnits is how many stored (and Stripe) units make one unit of the
	// currency: 100, or 1 for a zero-decimal currency.
	MinorUnits int
	// CardMinimum is Stripe's minimum card charge in minor units
	// (https://docs.stripe.com/currencies#minimum-and-maximum-charge-amounts),
	// or 0 when no Stripe account settles in the currency.
	CardMinimum int64
}

// FiatCurrencies are the supported fiat currencies, in display order. BTC is
// supported too, but is not listed: its amounts are in sats. To add a currency,
// add it here, in FIAT_CURRENCY_INFO in api-client (models/ticketing.ts), and
// in the currencies table, which holds the exchange rates.
var FiatCurrencies = []FiatCurrency{
	{Code: OrderCurrencyUSD, Symbol: "$", MinorUnits: 100, CardMinimum: 50},
	{Code: OrderCurrencyEUR, Symbol: "€", MinorUnits: 100, CardMinimum: 50},
	{Code: OrderCurrencyCAD, Symbol: "CA$", MinorUnits: 100, CardMinimum: 50},
	{Code: OrderCurrencyGBP, Symbol: "£", MinorUnits: 100, CardMinimum: 30},
	{Code: OrderCurrencyAUD, Symbol: "A$", MinorUnits: 100, CardMinimum: 50},
	{Code: OrderCurrencyNZD, Symbol: "NZ$", MinorUnits: 100, CardMinimum: 50},
	{Code: OrderCurrencyPYG, Symbol: "₲", MinorUnits: 1},
	{Code: OrderCurrencyMXN, Symbol: "MX$", MinorUnits: 100, CardMinimum: 1000},
}

// FiatCurrencyByCode returns the supported fiat currency with that code; false
// for BTC and any unsupported code.
func FiatCurrencyByCode(code OrderCurrency) (FiatCurrency, bool) {
	for _, c := range FiatCurrencies {
		if c.Code == code {
			return c, true
		}
	}
	return FiatCurrency{}, false
}

type PaymentMethod string

const (
	PaymentMethodLightning PaymentMethod = "lightning"
	PaymentMethodStripe    PaymentMethod = "stripe"
	PaymentMethodOnchain   PaymentMethod = "onchain"
	PaymentMethodOffline   PaymentMethod = "offline"
)

type OfflinePaymentMethod string

const (
	OfflinePaymentMethodCash         OfflinePaymentMethod = "cash"
	OfflinePaymentMethodCard         OfflinePaymentMethod = "card"
	OfflinePaymentMethodBankTransfer OfflinePaymentMethod = "transfer"
	OfflinePaymentMethodCheque       OfflinePaymentMethod = "cheque"
	OfflinePaymentMethodCrypto       OfflinePaymentMethod = "crypto"
	OfflinePaymentMethodPix          OfflinePaymentMethod = "pix"
	OfflinePaymentMethodAppAlipay    OfflinePaymentMethod = "alipay"
	OfflinePaymentMethodAppRevolut   OfflinePaymentMethod = "revolut"
	OfflinePaymentMethodAppWechat    OfflinePaymentMethod = "wechat"
	OfflinePaymentMethodAppWise      OfflinePaymentMethod = "wise"
	OfflinePaymentMethodAppZelle     OfflinePaymentMethod = "zelle"
	OfflinePaymentMethodOther        OfflinePaymentMethod = "other"
)

// AllOfflinePaymentMethods lists every recognized OfflinePaymentMethod value,
// so callers validating user input can check against this instead of
// duplicating the list (and risking drift as new methods are added above).
var AllOfflinePaymentMethods = []OfflinePaymentMethod{
	OfflinePaymentMethodCash,
	OfflinePaymentMethodCard,
	OfflinePaymentMethodBankTransfer,
	OfflinePaymentMethodCheque,
	OfflinePaymentMethodCrypto,
	OfflinePaymentMethodPix,
	OfflinePaymentMethodAppAlipay,
	OfflinePaymentMethodAppRevolut,
	OfflinePaymentMethodAppWechat,
	OfflinePaymentMethodAppWise,
	OfflinePaymentMethodAppZelle,
	OfflinePaymentMethodOther,
}

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentSubmitted PaymentStatus = "submitted"
	PaymentPaid      PaymentStatus = "paid"
	PaymentExpired   PaymentStatus = "expired"
	PaymentFailed    PaymentStatus = "failed"
	PaymentRefunded  PaymentStatus = "refunded"
	PaymentCancelled PaymentStatus = "cancelled"
)

type RefundStatus string

const (
	RefundPending    RefundStatus = "pending"
	RefundProcessing RefundStatus = "processing"
	RefundCompleted  RefundStatus = "completed"
	RefundFailed     RefundStatus = "failed"
)

type RefundMethod string

const (
	RefundMethodLightning       RefundMethod = "lightning"
	RefundMethodSatlantisWallet RefundMethod = "satlantis_wallet"
	RefundMethodStripe          RefundMethod = "stripe"
	RefundMethodOffline         RefundMethod = "offline"
)
