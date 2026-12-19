package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/compliance"
	"app/handlers/dashboard"
	"app/handlers/employees"
	"app/handlers/holidays"
	"app/handlers/leaves"
	"app/handlers/loans"
	"app/handlers/mfa"
	"app/handlers/notifications"
	"app/handlers/passwords"
	"app/handlers/payroll"
	"app/handlers/profile"
	"app/handlers/sessions"
	"app/handlers/timekeeping"
	"app/handlers/users"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/mfa/challenge", mfa.Show).Name("mfa.challenge")
		route.Post("/mfa/verify", mfa.Verify).Name("mfa.verify")
		route.Get("/forgot-password", passwords.ShowForgotPassword)
		route.Post("/forgot-password", passwords.SendResetLink)
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/profile", profile.Show).Name("profile")
		route.Get("/security", mfa.Security).Name("security")
		route.Post("/security/mfa/setup", mfa.Setup).Name("security.mfa.setup")
		route.Post("/security/mfa/confirm", mfa.Confirm).Name("security.mfa.confirm")
		route.Post("/security/mfa/backup-codes", mfa.RegenerateBackupCodes).Name("security.mfa.backup_codes")
		route.Post("/security/mfa/disable", mfa.Disable).Name("security.mfa.disable")
		route.Get("/users", users.Index).Name("users.index")
		route.Post("/users", users.Create).Name("users.store")
		route.Post("/users/{user}/access", users.UpdateAccess).Name("users.access")
		route.Post("/users/{user}/employee", users.LinkEmployee).Name("users.link_employee")
		route.Get("/employees", employees.Index).Name("employees.index")
		route.Get("/employees/create", employees.New).Name("employees.create")
		route.Post("/employees", employees.Create).Name("employees.store")
		route.Get("/employees/{employee}", employees.Show).Name("employees.show")
		route.Get("/employees/{employee}/edit", employees.Edit).Name("employees.edit")
		route.Get("/employees/{employee}/final-pay", employees.FinalPay).Name("employees.final_pay")
		route.Post("/employees/{employee}", employees.Update).Name("employees.update")
		route.Post("/employees/{employee}/delete", employees.Destroy).Name("employees.delete")
		route.Get("/holidays", holidays.Index).Name("holidays.index")
		route.Post("/holidays", holidays.Create).Name("holidays.store")
		route.Post("/holidays/presets", holidays.Presets).Name("holidays.presets")
		route.Get("/holidays/{holiday}", holidays.Show).Name("holidays.show")
		route.Post("/holidays/{holiday}", holidays.Update).Name("holidays.update")
		route.Post("/holidays/{holiday}/delete", holidays.Destroy).Name("holidays.delete")
		route.Get("/work-schedules", holidays.WorkSchedules).Name("work_schedules.index")
		route.Post("/work-schedules", holidays.CreateWorkSchedule).Name("work_schedules.store")
		route.Post("/work-schedules/{schedule}", holidays.UpdateWorkSchedule).Name("work_schedules.update")
		route.Post("/work-schedules/{schedule}/delete", holidays.DestroyWorkSchedule).Name("work_schedules.delete")
		route.Get("/leaves/balances", leaves.Balances).Name("leaves.balances")
		route.Get("/leaves/policies", leaves.Policies).Name("leaves.policies")
		route.Post("/leaves/policies", leaves.CreatePolicy).Name("leaves.policies.store")
		route.Post("/leaves/policies/accrual", leaves.Accrual).Name("leaves.accrual")
		route.Post("/leaves/policies/carryover", leaves.Carryover).Name("leaves.carryover")
		route.Post("/leaves/policies/{policy}", leaves.UpdatePolicy).Name("leaves.policies.update")
		route.Post("/leaves/policies/{policy}/delete", leaves.DeletePolicy).Name("leaves.policies.delete")
		route.Post("/leaves/credits", leaves.Allocate).Name("leaves.credits")
		route.Get("/leaves/credits/changes", leaves.Changes).Name("leaves.credit_changes")
		route.Get("/leaves/requests", leaves.Requests).Name("leaves.requests")
		route.Get("/leaves/requests/create", leaves.Create).Name("leaves.create")
		route.Post("/leaves/requests", leaves.Store).Name("leaves.store")
		route.Post("/leaves/requests/{leave}/approve", leaves.Approve).Name("leaves.approve")
		route.Post("/leaves/requests/{leave}/reject", leaves.Reject).Name("leaves.reject")
		route.Post("/leaves/requests/{leave}/cancel", leaves.Cancel).Name("leaves.cancel")
		route.Get("/leaves/sil", leaves.SilPreview).Name("leaves.sil")
		route.Get("/leaves/pending", leaves.Pending).Name("leaves.pending")
		route.Get("/payroll/runs", payroll.Runs).Name("payroll.runs")
		route.Get("/payroll/cutoff", payroll.Cutoff).Name("payroll.cutoff")
		route.Get("/payroll/runs/create", payroll.New).Name("payroll.create")
		route.Post("/payroll/runs", payroll.Create).Name("payroll.trigger")
		route.Post("/payroll/runs/thirteenth-month", payroll.CreateThirteenthMonth).Name("payroll.trigger_thirteenth_month")
		route.Post("/payroll/runs/{run}/approve", payroll.Approve).Name("payroll.approve")
		route.Post("/payroll/runs/{run}/disburse", payroll.Disburse).Name("payroll.disburse")
		route.Post("/payroll/runs/{run}/cancel", payroll.Cancel).Name("payroll.cancel")
		route.Get("/payroll/runs/{run}", payroll.Show).Name("payroll.run")
		route.Get("/payroll/runs/{run}/transmittal/{bank}", payroll.Transmittal).Name("payroll.transmittal")
		route.Post("/payroll/runs/{run}/payslips/generate", payroll.GenerateRunPayslipPDFs).Name("payroll.run_payslips_generate")
		route.Post("/payroll/runs/{run}/payslips/email", payroll.EmailRunPayslips).Name("payroll.run_payslips_email")
		route.Get("/payroll/runs/{run}/payslips.zip", payroll.DownloadRunPayslipZIP).Name("payroll.run_payslips_zip")
		route.Get("/payroll/payslips", payroll.Payslips).Name("payroll.payslips")
		route.Get("/payroll/payslips/{payslip}", payroll.PayslipShow).Name("payroll.payslip")
		route.Get("/payroll/payslips/{payslip}/pdf", payroll.PayslipPDF).Name("payroll.payslip_pdf")
		route.Post("/payroll/payslips/{payslip}/email", payroll.EmailPayslip).Name("payroll.payslip_email")
		route.Get("/loans", loans.Index).Name("loans.index")
		route.Post("/loans", loans.Create).Name("loans.store")
		route.Get("/loans/mine", loans.Mine).Name("loans.mine")
		route.Get("/loans/{loan}", loans.Show).Name("loans.show")
		route.Post("/loans/{loan}/payment", loans.RecordPayment).Name("loans.payment")
		route.Post("/loans/{loan}/deactivate", loans.Deactivate).Name("loans.deactivate")
		route.Get("/attendance", timekeeping.Recent).Name("timekeeping.recent")
		route.Get("/attendance/mine", timekeeping.Mine).Name("timekeeping.mine")
		route.Get("/attendance/employee", timekeeping.Index).Name("timekeeping.index")
		route.Post("/attendance/import", timekeeping.Import).Name("timekeeping.import")
		route.Post("/attendance/punch", timekeeping.Punch).Name("timekeeping.punch")
		route.Post("/attendance/correct", timekeeping.Correct).Name("timekeeping.correct")
		route.Get("/notifications", notifications.Index).Name("notifications.index")
		route.Get("/compliance/year-end", compliance.Index).Name("compliance.year_end")
		route.Get("/compliance/year-end/corrections", compliance.Corrections).Name("compliance.corrections")
		route.Post("/compliance/year-end/corrections", compliance.StoreCorrection).Name("compliance.correction_store")
		route.Post("/compliance/year-end/corrections/{correction}/review", compliance.ReviewCorrection).Name("compliance.correction_review")
		route.Post("/compliance/year-end/remittances", compliance.StoreRemittance).Name("compliance.remittance")
		route.Get("/compliance/year-end/{employee}", compliance.Show).Name("compliance.year_end_employee")
		route.Get("/compliance/year-end/{employee}/bir-2316.pdf", compliance.Bir2316PDF).Name("compliance.year_end_bir_2316")
		route.Get("/compliance/year-end/{employee}/evidence", compliance.Evidence).Name("compliance.evidence")
		route.Post("/compliance/year-end/{employee}/declaration", compliance.StoreDeclaration).Name("compliance.declaration")
		route.Post("/compliance/year-end/{employee}/previous-income", compliance.StorePreviousIncome).Name("compliance.previous_income")
		route.Post("/compliance/year-end/{employee}/settlement", compliance.StoreSettlement).Name("compliance.settlement")
		route.Post("/compliance/year-end/{employee}/issuance", compliance.Issue).Name("compliance.issuance")
		route.Post("/compliance/year-end/{employee}/issuance/void", compliance.Void).Name("compliance.issuance_void")
		route.Get("/compliance/withholding", compliance.Withholding).Name("compliance.withholding")
		route.Get("/compliance/bir-1604c", compliance.Alphalist).Name("compliance.alphalist")
		route.Get("/compliance/bir-1604c/download", compliance.DownloadAlphalist).Name("compliance.alphalist_download")
		route.Get("/compliance/dole-13th-month", compliance.DoleReport).Name("compliance.dole_report")
		route.Get("/compliance/dole-13th-month/download", compliance.DownloadDoleReport).Name("compliance.dole_report_download")
		route.Post("/compliance/documents", compliance.Upload).Name("compliance.document_store")
		route.Get("/compliance/documents/{document}/download", compliance.Download).Name("compliance.document_download")
		route.Post("/notifications/read-all", notifications.MarkAllRead).Name("notifications.read_all")
		route.Post("/notifications/{notification}/read", notifications.MarkRead).Name("notifications.read")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
