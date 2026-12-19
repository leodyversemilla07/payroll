// Package mails holds the emails the application sends.
package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

// PayslipEmail is the payslip of an employee for one cutoff. The protected PDF
// is the attachment; the body names the employer, the cutoff, and how the
// document opens, and never repeats the pay — the figures stay inside the
// protected attachment.
type PayslipEmail struct {
	// EmployeeName is the name of the employee.
	EmployeeName string

	// EmployeeEmail is the address the payslip is sent to.
	EmployeeEmail string

	// OrganizationName is the employer.
	OrganizationName string

	// CutoffDescription names the cutoff the payslip covers.
	CutoffDescription string

	// PaymentDate is the day the employer pays.
	PaymentDate string

	// PasswordHint tells the employee how the attachment opens.
	PasswordHint string

	// PDF is the protected payslip document.
	PDF []byte

	// FileName is the name of the attachment.
	FileName string
}

// Build returns the message the mailer sends. The payslip goes to the employee
// it is about, and nothing else is a recipient.
func (m PayslipEmail) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{mail.Addr(m.EmployeeEmail, m.EmployeeName)},
		Subject: fmt.Sprintf("Your payslip · %s", m.CutoffDescription),
		View:    "mails.payslip",
		Data:    m,
		Attachments: []mail.Attachment{
			mail.AttachData(m.PDF, m.FileName),
		},
	}
}
