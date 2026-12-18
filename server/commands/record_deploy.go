package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/actions"
)

// RecordDeploy is the last step of deploy/deploy.sh and deploy/rollback.sh, so the dashboard shows when the site last changed.
type RecordDeploy struct {
	kind   string
	commit string
}

func (*RecordDeploy) Name() string { return "deploy:record" }
func (*RecordDeploy) Description() string {
	return "Record a finished deploy or rollback for the admin dashboard"
}

func (d *RecordDeploy) Flags(flags *flag.FlagSet) {
	flags.StringVar(&d.kind, "kind", actions.DeployKind, "`deploy` or `rollback`")
	flags.StringVar(&d.commit, "commit", "", "The git `commit` now running")
}

func (d *RecordDeploy) Run(ctx context.Context, c *console.Console) error {
	if err := actions.RecordDeploy(ctx, d.kind, d.commit); err != nil {
		return err
	}
	c.Successf("Recorded the %s.", d.kind)

	return nil
}
