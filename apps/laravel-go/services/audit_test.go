package services

import (
	"testing"

	"app/models"
)

func TestTheAuditEntryRedactsTheSensitiveFieldsOfARecord(t *testing.T) {
	entry, ok := jsonValue(map[string]any{
		"id":                "employee-1",
		"firstName":         "Juan",
		"tin":               "123-456-789",
		"sssNo":             "12-345-6789-0",
		"bankAccountName":   "Juan Dela Cruz",
		"bankAccountNumber": "0123456789",
		"password":          "secret",
		"mfaSecret":         "secret",
		"backupCodes":       "ABCD-EFGH",
	})
	if !ok {
		t.Fatal("the audit entry holds no value")
	}

	fields := entry.V

	for _, field := range []string{
		"tin",
		"sssNo",
		"bankAccountName",
		"bankAccountNumber",
		"password",
		"mfaSecret",
		"backupCodes",
	} {
		value, ok := fields[field].(string)
		if !ok {
			t.Fatalf("the field %q holds no value", field)
		}

		if value != redacted {
			t.Fatalf("the field %q holds %q, expected the redacted value", field, value)
		}
	}

	if fields["firstName"] != "Juan" {
		t.Fatalf("the field \"firstName\" holds %q, expected the name", fields["firstName"])
	}

	if fields["id"] != "employee-1" {
		t.Fatalf("the field \"id\" holds %q, expected the identifier", fields["id"])
	}
}

func TestTheAuditEntryRedactsTheSensitiveFieldsOfAModel(t *testing.T) {
	entry, ok := jsonValue(models.Employee{
		ID:                "employee-1",
		FirstName:         "Juan",
		LastName:          "Dela Cruz",
		TIN:               "123-456-789",
		SSSNo:             "12-345-6789-0",
		BankAccountNumber: "0123456789",
		ContactNumber:     "09171234567",
	})
	if !ok {
		t.Fatal("the audit entry holds no value")
	}

	fields := entry.V

	for _, field := range []string{"tin", "sss_no", "bank_account_number", "contact_number"} {
		value, ok := fields[field].(string)
		if !ok {
			t.Fatalf("the field %q holds no value", field)
		}

		if value != redacted {
			t.Fatalf("the field %q holds %q, expected the redacted value", field, value)
		}
	}

	if fields["first_name"] != "Juan" {
		t.Fatalf("the field \"first_name\" holds %q, expected the name", fields["first_name"])
	}
}
