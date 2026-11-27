package mysql

import "testing"

func TestQuoteLiteral(t *testing.T) {
	got := QuoteLiteral(`al'ice\test`)
	want := `'al''ice\\test'`
	if got != want {
		t.Errorf("QuoteLiteral() = %s, want %s", got, want)
	}
}

func TestQuoteIdentifier(t *testing.T) {
	got := QuoteIdentifier("my`db")
	want := "`my``db`"
	if got != want {
		t.Errorf("QuoteIdentifier() = %s, want %s", got, want)
	}
}
