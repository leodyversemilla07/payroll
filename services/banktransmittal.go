package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// BankFormat is a bank the employer may pay through.
type BankFormat string

const (
	// BankBDO is BDO Auto-Credit.
	BankBDO BankFormat = "BDO"

	// BankBPI is BPI ExpressLink and BizLink.
	BankBPI BankFormat = "BPI"

	// BankUnionBank is The Portal Corporate.
	BankUnionBank BankFormat = "UNIONBANK"

	// BankMetrobank is Metrobank Direct Corporate Banking.
	BankMetrobank BankFormat = "METROBANK"
)

// BankFormats are the banks the transmittal can be written for.
var BankFormats = []BankFormat{BankBDO, BankBPI, BankUnionBank, BankMetrobank}

// The failures of the bank transmittal.
var (
	// ErrBankRunNotFound means the run does not belong to the organization.
	ErrBankRunNotFound = errors.New("compliance: the payroll run does not belong to the organization")

	// ErrBankRunNotPayable means the run is not approved or disbursed yet.
	ErrBankRunNotPayable = errors.New("compliance: a bank transmittal requires an approved or disbursed payroll run")

	// ErrBankNoPayslips means the run holds no payslip of the bank.
	ErrBankNoPayslips = errors.New("compliance: the payroll run holds no payslip of this bank")

	// ErrBankAccountNumber means a payslip holds a missing or a placeholder
	// account number.
	ErrBankAccountNumber = errors.New("compliance: the bank transmittal holds a missing or a placeholder account number")

	// ErrBankUnsafeField means a field of the file would be read as a
	// formula by the bank.
	ErrBankUnsafeField = errors.New("compliance: the bank transmittal holds an unsafe field")

	// ErrBankFormat means the bank is unknown.
	ErrBankFormat = errors.New("compliance: the bank format is unknown")
)

// BankTransmittalItem is one account of the file.
type BankTransmittalItem struct {
	// EmployeeNumber is the number of the employee the payment pays.
	EmployeeNumber string `json:"employee_number"`

	// AccountName is the name of the account.
	AccountName string `json:"account_name"`

	// AccountNumber is the number of the account.
	AccountNumber string `json:"account_number"`

	// BankName is the bank of the account.
	BankName string `json:"bank_name"`

	// AmountCents is the amount of the payment, in centavos.
	AmountCents int64 `json:"amount_cents"`

	// Remarks is the reference of the payment.
	Remarks string `json:"remarks"`
}

// BankTransmittal is the file a bank reads to pay the employees.
type BankTransmittal struct {
	// Format is the bank the file is written for.
	Format BankFormat `json:"format"`

	// Filename is the name of the file.
	Filename string `json:"filename"`

	// CSV is the content of the file.
	CSV string `json:"csv"`

	// Items are the payments of the file.
	Items []BankTransmittalItem `json:"items"`

	// TotalCents is the sum of the payments, in centavos.
	TotalCents int64 `json:"total_cents"`
}

// unsafeCSVField refuses a field a bank would read as a formula.
var unsafeCSVField = regexp.MustCompile(`^[\s]*[=+@-]|[\r\n]`)

// csvField writes a field of the file.
func csvField(value string) (string, error) {
	if unsafeCSVField.MatchString(value) {
		return "", ErrBankUnsafeField
	}

	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`, nil
}

// BuildBankTransmittal writes the file a bank reads to pay the employees of
// a run.
//
// The file holds only the accounts of the bank, and never a missing or a
// placeholder account number: an instruction that names no account is not a
// payment.
func BuildBankTransmittal(ctx context.Context, payrollRunID string, format BankFormat, organizationID string) (BankTransmittal, error) {
	if !isBankFormat(format) {
		return BankTransmittal{}, fmt.Errorf("%w: %q", ErrBankFormat, format)
	}

	run, err := model.Query[models.PayrollRun]().
		Where("id", "=", payrollRunID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BankTransmittal{}, ErrBankRunNotFound
		}

		return BankTransmittal{}, err
	}

	if run.Status != models.PayrollApproved && run.Status != models.PayrollDisbursed {
		return BankTransmittal{}, ErrBankRunNotPayable
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", payrollRunID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return BankTransmittal{}, err
	}

	items := make([]BankTransmittalItem, 0, len(payslips))
	total := int64(0)

	for _, payslip := range payslips {
		employee, err := model.Query[models.Employee]().
			Where("id", "=", payslip.EmployeeID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}

			return BankTransmittal{}, err
		}

		if !strings.Contains(strings.ToUpper(employee.BankName), string(format)) {
			continue
		}

		account := strings.TrimSpace(employee.BankAccountNumber)
		if account == "" || strings.Trim(account, "0") == "" {
			return BankTransmittal{}, ErrBankAccountNumber
		}

		name := strings.TrimSpace(employee.BankAccountName)
		if name == "" {
			name = strings.TrimSpace(employee.FirstName + " " + employee.LastName)
		}

		items = append(items, BankTransmittalItem{
			EmployeeNumber: employee.EmployeeNumber,
			AccountName:    name,
			AccountNumber:  account,
			BankName:       employee.BankName,
			AmountCents:    payslip.NetPayCents,
			Remarks:        "PAYROLL-" + shortID(payslip.ID),
		})

		total += payslip.NetPayCents
	}

	if len(items) == 0 {
		return BankTransmittal{}, fmt.Errorf("%w: %s", ErrBankNoPayslips, format)
	}

	content, err := formatBankTransmittal(format, items)
	if err != nil {
		return BankTransmittal{}, err
	}

	return BankTransmittal{
		Format:     format,
		Filename:   bankTransmittalFilename(format, run),
		CSV:        content,
		Items:      items,
		TotalCents: total,
	}, nil
}

// formatBankTransmittal writes the file in the layout of the bank.
func formatBankTransmittal(format BankFormat, items []BankTransmittalItem) (string, error) {
	rows := make([][]string, 0, len(items))

	for _, item := range items {
		amount := payroll.FormatCentavosToPesos(payroll.Centavos(item.AmountCents))

		switch format {
		case BankBDO:
			// BDO Auto-Credit: Account No, Amount, Beneficiary Name, Reference.
			rows = append(rows, []string{
				item.AccountNumber,
				amount,
				item.AccountName,
				item.EmployeeNumber,
				item.Remarks,
			})
		case BankBPI:
			// BPI ExpressLink and BizLink: BPI Account No, Payee Name, Amount, Ref.
			rows = append(rows, []string{
				item.AccountNumber,
				item.AccountName,
				amount,
				item.Remarks,
			})
		case BankUnionBank:
			// The Portal Corporate: Recipient Account, Recipient Name, Amount, Currency, Remarks.
			rows = append(rows, []string{
				item.AccountNumber,
				item.AccountName,
				amount,
				"PHP",
				item.Remarks,
				item.EmployeeNumber,
			})
		case BankMetrobank:
			// Metrobank Direct Corporate Banking.
			rows = append(rows, []string{
				item.AccountNumber,
				amount,
				item.AccountName,
				item.Remarks,
			})
		}
	}

	var headers []string

	switch format {
	case BankBDO:
		headers = []string{"Account_Number", "Amount", "Beneficiary_Name", "Employee_ID", "Reference"}
	case BankBPI:
		headers = []string{"BPI_Account_Number", "Payee_Name", "Amount", "Remarks"}
	case BankUnionBank:
		headers = []string{"Recipient_Account", "Recipient_Name", "Amount", "Currency", "Remarks", "Employee_ID"}
	case BankMetrobank:
		headers = []string{"Metrobank_Account", "Amount", "Customer_Name", "Description"}
	}

	lines := make([]string, 0, len(rows)+1)
	lines = append(lines, strings.Join(headers, ","))

	for _, row := range rows {
		fields := make([]string, 0, len(row))

		for index, value := range row {
			// The currency of UnionBank is a fixed literal, and the amounts
			// are written as decimal strings.
			if format == BankUnionBank && index == 3 {
				fields = append(fields, `"PHP"`)

				continue
			}

			if isBankAmountColumn(format, index) {
				fields = append(fields, value)

				continue
			}

			field, err := csvField(value)
			if err != nil {
				return "", err
			}

			fields = append(fields, field)
		}

		lines = append(lines, strings.Join(fields, ","))
	}

	return strings.Join(lines, "\r\n"), nil
}

// isBankAmountColumn reports whether a column holds an amount, which is
// written as a decimal string and never quoted.
func isBankAmountColumn(format BankFormat, index int) bool {
	switch format {
	case BankBDO:
		return index == 1
	case BankBPI:
		return index == 2
	case BankUnionBank:
		return index == 2
	case BankMetrobank:
		return index == 1
	}

	return false
}

// isBankFormat reports whether the bank is known.
func isBankFormat(format BankFormat) bool {
	for _, known := range BankFormats {
		if known == format {
			return true
		}
	}

	return false
}

// bankTransmittalFilename names the file.
func bankTransmittalFilename(format BankFormat, run models.PayrollRun) string {
	return fmt.Sprintf("%s-transmittal-%s.csv", strings.ToLower(string(format)), run.PaymentDate.String())
}

// shortID reads the first characters of an identifier, for the reference of
// a payment.
func shortID(id string) string {
	if len(id) <= 8 {
		return id
	}

	return id[:8]
}

// BankTransmittalDeadline is the day the BIR 1601-C return of a month is
// due: the 10th day of the following month, or January 15 for the December
// return.
func BankTransmittalDeadline(year, month int) time.Time {
	if month == 12 {
		return time.Date(year+1, time.January, 15, 0, 0, 0, 0, time.UTC)
	}

	return time.Date(year, time.Month(month+1), 10, 0, 0, 0, 0, time.UTC)
}
