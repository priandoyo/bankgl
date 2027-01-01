package main

import "testing"

func TestBalancedDepositJournal(t *testing.T) {
	lines := []JournalLine{
		{AccountID: "GL-CASH", Debit: 10000000},
		{AccountID: "C001", Credit: 10000000},
	}

	if err := validateJournal(lines); err != nil {
		t.Fatalf("expected balanced journal, got error: %v", err)
	}
}

func TestBalancedTransferJournal(t *testing.T) {
	lines := []JournalLine{
		{AccountID: "C001", Debit: 2000000},
		{AccountID: "C002", Credit: 2000000},
	}

	if err := validateJournal(lines); err != nil {
		t.Fatalf("expected balanced transfer, got error: %v", err)
	}
}

func TestUnbalancedJournal(t *testing.T) {
	lines := []JournalLine{
		{AccountID: "GL-CASH", Debit: 10000000},
		{AccountID: "C001", Credit: 9000000},
	}

	if err := validateJournal(lines); err == nil {
		t.Fatal("expected unbalanced journal to fail")
	}
}

func TestNegativeJournalAmount(t *testing.T) {
	lines := []JournalLine{
		{AccountID: "GL-CASH", Debit: -10000000},
		{AccountID: "C001", Credit: -10000000},
	}

	if err := validateJournal(lines); err == nil {
		t.Fatal("expected negative amounts to fail")
	}
}

func TestJournalLineCannotHaveBothSides(t *testing.T) {
	lines := []JournalLine{
		{AccountID: "C001", Debit: 10000000, Credit: 10000000},
		{AccountID: "C002", Credit: 10000000},
	}

	if err := validateJournal(lines); err == nil {
		t.Fatal("expected journal line with debit and credit to fail")
	}
}

func TestJournalCannotBeEmpty(t *testing.T) {
	if err := validateJournal(nil); err == nil {
		t.Fatal("expected empty journal to fail")
	}
}

func TestJournalCannotHaveZeroValue(t *testing.T) {
	lines := []JournalLine{
		{AccountID: "C001", Debit: 0},
		{AccountID: "C002", Credit: 0},
	}

	if err := validateJournal(lines); err == nil {
		t.Fatal("expected zero-value journal to fail")
	}
}
