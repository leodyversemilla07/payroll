package services

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

// ErrRunHasNoPayslips means the payroll run holds no payslip, so there is
// nothing to bundle.
var ErrRunHasNoPayslips = errors.New("payslips: the payroll run has no payslips to download")

// RunPayslipResult is the outcome of the batch generation.
type RunPayslipResult struct {
	// Total is the number of payslips the run holds.
	Total int

	// Generated is the number of documents that were generated.
	Generated int
}

// GenerateRunPayslipPDFs renders the document of every payslip of a run and
// stores it, so the run's documents are ready before they are asked for.
//
// Generating a document is not sending it: the document stays in the employer's
// storage until someone downloads it or it is emailed, and an email is never
// sent by this step.
func GenerateRunPayslipPDFs(ctx context.Context, runID, organizationID string) (RunPayslipResult, error) {
	run, err := model.Query[models.PayrollRun]().
		Where("id", "=", runID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RunPayslipResult{}, ErrPayrollRunNotFound
		}

		return RunPayslipResult{}, err
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		Get(ctx)
	if err != nil {
		return RunPayslipResult{}, err
	}

	result := RunPayslipResult{Total: len(payslips)}

	for _, payslip := range payslips {
		if _, err := PayslipPDF(ctx, payslip.ID, organizationID); err != nil {
			return RunPayslipResult{}, err
		}

		result.Generated++
	}

	return result, nil
}

// RunPayslipZip is the bundle of the documents of a run.
type RunPayslipZip struct {
	// Data is the ZIP content.
	Data []byte

	// FileName is the name the bundle is downloaded with.
	FileName string
}

// DownloadRunPayslipZIP bundles the document of every payslip of a run into a
// single ZIP, ordered by the employee number.
//
// A document that was already generated is read from storage; one that was
// not is rendered now and stored, so the bundle is whole and the next request
// is fast. The bundle is the payslips of the run, nothing else.
func DownloadRunPayslipZIP(ctx context.Context, runID, organizationID string) (RunPayslipZip, error) {
	run, err := model.Query[models.PayrollRun]().
		Where("id", "=", runID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RunPayslipZip{}, ErrPayrollRunNotFound
		}

		return RunPayslipZip{}, err
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		With("employee").
		Get(ctx)
	if err != nil {
		return RunPayslipZip{}, err
	}

	if len(payslips) == 0 {
		return RunPayslipZip{}, ErrRunHasNoPayslips
	}

	sort.SliceStable(payslips, func(i, j int) bool {
		return employeeNumberOf(payslips[i]) < employeeNumberOf(payslips[j])
	})

	var buffer bytes.Buffer

	bundle := zip.NewWriter(&buffer)

	paymentDate := run.PaymentDate.In(time.UTC)

	for _, payslip := range payslips {
		data, err := payslipPDFBytes(ctx, payslip, organizationID)
		if err != nil {
			return RunPayslipZip{}, err
		}

		writer, err := bundle.Create(PayslipFileName(employeeNumberOf(payslip), paymentDate))
		if err != nil {
			return RunPayslipZip{}, err
		}

		if _, err := writer.Write(data); err != nil {
			return RunPayslipZip{}, err
		}
	}

	if err := bundle.Close(); err != nil {
		return RunPayslipZip{}, err
	}

	fileName := fmt.Sprintf("PayrollRun_%s_%s_Payslips.zip", run.CutoffSequence, paymentDate.Format("20060102"))

	return RunPayslipZip{Data: buffer.Bytes(), FileName: fileName}, nil
}

// payslipPDFBytes reads the stored document of a payslip, and renders and
// stores it when it is not there yet.
func payslipPDFBytes(ctx context.Context, payslip models.Payslip, organizationID string) ([]byte, error) {
	if payslip.PDFStoragePath != nil && *payslip.PDFStoragePath != "" {
		if data, err := storage.From(ctx).Disk("documents").Get(ctx, *payslip.PDFStoragePath); err == nil {
			return data, nil
		}
	}

	document, err := PayslipPDF(ctx, payslip.ID, organizationID)
	if err != nil {
		return nil, err
	}

	return document.Data, nil
}

// employeeNumberOf reads the employee number of a payslip, safely.
func employeeNumberOf(payslip models.Payslip) string {
	if payslip.Employee == nil {
		return ""
	}

	return payslip.Employee.EmployeeNumber
}
