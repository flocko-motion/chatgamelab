// package: core / budget notices
// type:    logic
// job:     tells a key's owner that the key became economical or spent: the bell's entries, and a mail once a month each
// limits:  the state itself is budget.go's; the bell's mechanism is notification.go's; sending is go/mail's
package core

import (
	"context"
	"strings"
	"time"

	"cgl/core/internal/store"
	"cgl/db"
	"cgl/lang"
	"cgl/log"
	"cgl/mail"

	"github.com/google/uuid"
)

// A key's owner hears two facts per key (spec: Notifications): it became
// economical, and it spent its budget. Each is a bell entry about the key,
// there while it is true and not acknowledged: a new month and a changed
// budget start afresh (the entry's time is the later of the two). Only the
// current state has an entry: a spent key's economical entry goes. Each is
// also mailed, once a month, where the site sends mail and the owner has an
// address.

// BudgetNotice is what a budget's notification says: the key, its amounts,
// what it spent this month, and the day the month starts afresh.
type BudgetNotice struct {
	KeyID      uuid.UUID
	KeyName    string
	EconomyEUR *int32
	StopEUR    *int32
	SpentEUR   float64
	Renews     time.Time // the first day of the next month, as a date
}

// mayHearOfOwnKeys: whoever owns keys hears of their budgets, {Manage,
// ApiKey, Own}.
func mayHearOfOwnKeys(ctx context.Context) bool { return mayCreateKey(ctx) }

// budgetNews are the owner's keys in state, as entries about each key, from
// where the user's notifications of the type about that key start.
func budgetNews(t NotificationType, state BudgetState) func(ctx context.Context, user uuid.UUID) ([]Notification, error) {
	return func(ctx context.Context, user uuid.UUID) ([]Notification, error) {
		q := store.Queries()
		keys, err := q.V2OwnBudgetKeys(ctx, user)
		if err != nil {
			return nil, err
		}
		now := time.Now()
		m := budgetMonth(now)
		monthBegan := time.Date(m.First.Year(), m.First.Month(), 1, 0, 0, 0, 0, berlin)
		var out []Notification
		for _, k := range keys {
			b := budgetOf(k.BudgetEconomyEur, k.BudgetStopEur)
			spent, err := keySpentEUR(ctx, k.ID, m)
			if err != nil {
				return nil, err
			}
			if b.State(spent) != state {
				continue
			}
			at := monthBegan
			if k.BudgetSetAt.Valid && k.BudgetSetAt.Time.After(at) {
				at = k.BudgetSetAt.Time
			}
			id := k.ID
			start, err := q.V2NotificationStart(ctx, db.V2NotificationStartParams{
				UserID: user, Type: string(t), Subject: uuid.NullUUID{UUID: id, Valid: true},
			})
			if err != nil {
				return nil, err
			}
			if !start.Known || !at.After(start.Start) {
				continue
			}
			out = append(out, Notification{Type: t, Subject: &id, Count: 1, At: at, Budget: &BudgetNotice{
				KeyID: id, KeyName: k.Name, EconomyEUR: b.EconomyEUR, StopEUR: b.StopEUR,
				SpentEUR: spent, Renews: m.Next,
			}})
		}
		return out, nil
	}
}

// mailBudgetState mails key's owner that the key reached state in month,
// unless it was mailed already: once a month each, never economical after
// spent. The mail goes on its own, so the turn that found the state does
// not wait for it; one that fails is logged.
func mailBudgetState(ctx context.Context, key uuid.UUID, state BudgetState, m month) {
	q := store.Queries()
	marked, err := q.V2MarkBudgetMailed(ctx, db.V2MarkBudgetMailedParams{ID: key, Month: m.Name, State: string(state)})
	if err != nil || len(marked) == 0 {
		if err != nil {
			log.Warn("a budget's mail could not be recorded, so none goes", "key_id", key, "error", err)
		}
		return
	}
	k, err := q.V2KeyBudget(ctx, key)
	if err != nil || k.OwnerEmail == "" {
		return
	}
	spent, err := keySpentEUR(ctx, key, m)
	if err != nil {
		return
	}
	server, _, err := mailServer(ctx)
	if err != nil {
		log.Warn("mail settings unreadable, logging the budget's mail instead", "error", err)
	}
	site := DefaultBranding()
	if stored, err := storedBranding(ctx, q); err == nil {
		site = applyBranding(stored)
	}
	budget := budgetOf(k.BudgetEconomyEur, k.BudgetStopEur)
	msg := budgetMail(state, BudgetNotice{
		KeyID: key, KeyName: k.Name, EconomyEUR: budget.EconomyEUR, StopEUR: budget.StopEUR,
		SpentEUR: spent, Renews: m.Next,
	}, k.OwnerName, k.OwnerLanguage, site)
	msg.To = k.OwnerEmail
	go func() { _ = mail.Send(server, msg) }() // Send logs its failures
}

// budgetMail is the mail that the key reached state, in language.
func budgetMail(state BudgetState, n BudgetNotice, name, language string, b Branding) mail.Message {
	vars := map[string]string{
		"name":         name,
		"key":          n.KeyName,
		"economy":      euros(n.EconomyEUR, language),
		"stop":         euros(n.StopEUR, language),
		"spent":        lang.Euros(language, n.SpentEUR),
		"renews":       lang.Date(language, n.Renews),
		"siteName":     b.SiteName,
		"operatorName": b.OperatorName,
	}
	text := func(key string) string { return lang.Text(language, "mail.budget."+key, vars) }
	var body strings.Builder
	line := func(s string) { body.WriteString(s + "\n") }
	line(text("greeting"))
	line("")
	line(text(string(state)))
	line("")
	line(text("spentSoFar"))
	line(text("estimated"))
	line(text("renews"))
	line("")
	line(text("where"))
	line("")
	line(text("signature"))
	return mail.Message{Subject: text(string(state) + "Subject"), Body: body.String()}
}

// euros is a budget's amount as language writes euros, or a dash without
// one.
func euros(amount *int32, language string) string {
	if amount == nil {
		return "–"
	}
	return lang.Euros(language, float64(*amount))
}
