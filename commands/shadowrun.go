package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// ShadowRun recomputes a payroll run and compares every amount with the
// payslips that were written.
//
// The command writes nothing. It is a review tool: it says where the
// recomputation and the recorded run disagree, and it never says that a
// payroll was correct.
type ShadowRun struct {
	organizationID string
	runID          string
	cutoffStart    string
	cutoffEnd      string
}

func (*ShadowRun) Name() string { return "payroll:shadow-run" }
func (*ShadowRun) Description() string {
	return "Recompute a payroll run and compare every amount without writing"
}

func (s *ShadowRun) Flags(flags *flag.FlagSet) {
	flags.StringVar(&s.organizationID, "organization", "", "The organization to recompute (omit when the run is unique)")
	flags.StringVar(&s.runID, "run", "", "The payroll run to recompute")
	flags.StringVar(&s.cutoffStart, "cutoff-start", "", "The first day of the cutoff, when the run is found by its cutoff")
	flags.StringVar(&s.cutoffEnd, "cutoff-end", "", "The last day of the cutoff, when the run is found by its cutoff")
}

func (s *ShadowRun) Run(ctx context.Context, c *console.Console) error {
	runID := s.runID

	if runID == "" && (s.cutoffStart == "" || s.cutoffEnd == "") {
		c.Error("Name the run with --run, or the cutoff with --cutoff-start and --cutoff-end.")

		return console.Exit(2)
	}

	if runID == "" {
		runs, err := model.Query[models.PayrollRun]().
			When(s.organizationID != "", func(query *model.Builder[models.PayrollRun]) *model.Builder[models.PayrollRun] {
				return query.Where("organizationId", "=", s.organizationID)
			}).
			Where("cutoffStartDate", "=", s.cutoffStart).
			Where("cutoffEndDate", "=", s.cutoffEnd).
			Get(ctx)
		if err != nil {
			return err
		}

		if len(runs) == 0 {
			c.Error("No payroll run exists for that cutoff.")

			return console.Exit(3)
		}

		if len(runs) > 1 {
			c.Error("More than one payroll run exists for that cutoff; name the run with --run.")

			return console.Exit(3)
		}

		runID = runs[0].ID
	}

	organizationID := s.organizationID

	if organizationID == "" {
		run, err := model.Query[models.PayrollRun]().Where("id", "=", runID).First(ctx)
		if err != nil {
			return err
		}

		organizationID = run.OrganizationID
	}

	result, err := services.ShadowRun(ctx, organizationID, runID)
	if err != nil {
		return err
	}

	for _, line := range services.ShadowRunSummary(result) {
		c.Line(line)
	}

	// The command writes nothing; this only proves the loan balances and
	// the payslips were left alone.
	payslips, err := db.Table("Payslip").Where("payrollRunId", "=", runID).Count(ctx)
	if err != nil {
		return err
	}

	fmt.Fprintf(c.Stdout(), "\nThe recomputation compared %d payslips and found %d differing amounts. The run still holds %d payslips.\n", result.ComparedEmployees, len(result.Differences), payslips)

	if len(result.Differences) > 0 || len(result.NotReproduced) > 0 || len(result.Missing) > 0 || len(result.Extra) > 0 {
		return console.Exit(3)
	}

	return nil
}
