// package: lang / server-side formats
// type:    logic
// job:     money and dates as a language writes them, for what the server writes itself, such as mails
// limits:  euros and days only; the patterns are texts of the locales (mail.format.*)
package lang

import (
	"fmt"
	"math"
	"time"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
)

// Euros is an estimated amount in whole euros as language writes money: its
// digits, the sign where the language's pattern puts it (mail.format.euros).
// An amount above nothing and below one euro reads as "< 1 €": an estimate
// gives no cents.
func Euros(lang string, amount float64) string {
	tag, err := language.Parse(lang)
	if err != nil {
		tag = language.English
	}
	whole := math.Round(amount)
	if amount > 0 && amount < 1 {
		whole = 1
	}
	digits := message.NewPrinter(tag).Sprint(number.Decimal(whole, number.Scale(0)))
	money := Text(lang, "mail.format.euros", map[string]string{"amount": digits})
	if amount > 0 && amount < 1 {
		return "< " + money
	}
	return money
}

// Date is a day as language writes dates (mail.format.date): its day, month
// and year in the language's order and marks.
func Date(lang string, day time.Time) string {
	return Text(lang, "mail.format.date", map[string]string{
		"day":   fmt.Sprintf("%02d", day.Day()),
		"month": fmt.Sprintf("%02d", int(day.Month())),
		"year":  fmt.Sprintf("%d", day.Year()),
	})
}
