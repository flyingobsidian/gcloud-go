package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	bigtableadmin "google.golang.org/api/bigtableadmin/v2"
)

func (s *bigtableCmds) initBigtableTablesRestore() {
	f := s.bigtableTablesRestoreCmd.Flags()
	f.BoolVar(&s.flagBTTblRestoreDeletionProtection, "deletion-protection", false,
		"Indicates whether the restored table is protected against deletion. "+
			"Defaults to disabled if not specified. Use --no-deletion-protection to disable explicitly.")
	f.BoolVar(&s.flagBTTblRestoreNoDeletionProtection, "no-deletion-protection", false,
		"Restore the table with deletion protection disabled")
	f.BoolVar(&s.flagBTTblRestoreEnableAutoBackup, "enable-automated-backup", false,
		"Enables the default automated backup policy (retention_period=7d, "+
			"frequency=1d) for the table. If omitted, the table has no automated backup policy.")
	// --no-enable-automated-backup (596.0.0, undocumented in Python) sends a
	// disabled policy.
	f.BoolVar(&s.flagBTTblRestoreNoEnableAutoBackup, "no-enable-automated-backup", false,
		"Restore the table with automated backup explicitly disabled")
	_ = f.MarkHidden("no-enable-automated-backup")
	f.StringVar(&s.flagBTTblRestoreAutoBackupKeepHot, "automated-backup-keep-hot-duration", "",
		"The amount of time that automated backups remain hot, in the format of `24h` for 24 hours. "+
			"If specified, the backups created by this policy are `HOT` backups. If not specified, the "+
			"backups are `STANDARD` backups. The value must be at least `24h` and at most `10d`, and can't "+
			"exceed the policy's retention period. Only SSD instances support `HOT` automated backups. "+
			"Setting this flag enables automated backup for the table.")
	f.StringVar(&s.flagBTTblRestoreAutoBackupRetention, "automated-backup-retention-period", "",
		"The retention period of automated backup in the format of `30d` for 30 days. "+
			"Min retention period is `3d` and max is `90d`. Setting this flag enables "+
			"automated backup for the table. If not specified, it defaults to 7 days.")
	f.StringSliceVar(&s.flagBTTblRestoreAutoBackupLocations, "automated-backup-locations", nil,
		"List of Cloud Bigtable zones where you can create automated backups, in the "+
			"format `projects/{project}/locations/{zone}`. If empty, automated backups are "+
			"created in all zones of the instance. Setting this flag enables automated backup.")
	s.bigtableTablesRestoreCmd.MarkFlagsMutuallyExclusive("deletion-protection", "no-deletion-protection")
	s.bigtableTablesRestoreCmd.MarkFlagsMutuallyExclusive("enable-automated-backup", "automated-backup-retention-period")
	s.bigtableTablesRestoreCmd.MarkFlagsMutuallyExclusive("enable-automated-backup", "automated-backup-locations")
	s.bigtableTablesRestoreCmd.MarkFlagsMutuallyExclusive("enable-automated-backup", "automated-backup-keep-hot-duration")
	s.bigtableTablesRestoreCmd.MarkFlagsMutuallyExclusive("enable-automated-backup", "no-enable-automated-backup")
	for _, f := range []string{"automated-backup-retention-period", "automated-backup-locations", "automated-backup-keep-hot-duration"} {
		s.bigtableTablesRestoreCmd.MarkFlagsMutuallyExclusive("no-enable-automated-backup", f)
	}
}

// formatDurationForJSON renders a gcloud duration as protobuf JSON seconds
// ("604800s"), like gcloud-python's times.FormatDurationForJson.
func formatDurationForJSON(s, flag string) (string, error) {
	d, err := parseGcloudDuration(s)
	if err != nil {
		return "", fmt.Errorf("argument %s: %v", flag, err)
	}
	return strconv.FormatFloat(d.Seconds(), 'f', -1, 64) + "s", nil
}

// btRestoreAutomatedBackupPolicy mirrors gcloud-python's
// BuildAutomatedBackupPolicyFromCreateTableArgs (596.0.0):
// --no-enable-automated-backup yields a disabled policy,
// --enable-automated-backup the default 7d/1d policy; a retention period,
// locations or keep-hot duration yield a policy with that retention (default
// 7d) and no explicit frequency; otherwise nil.
func (s *bigtableCmds) btRestoreAutomatedBackupPolicy(cmd *cobra.Command) (*bigtableadmin.AutomatedBackupPolicy, error) {
	if s.flagBTTblRestoreNoEnableAutoBackup {
		return &bigtableadmin.AutomatedBackupPolicy{Disabled: true}, nil
	}
	if s.flagBTTblRestoreEnableAutoBackup {
		return &bigtableadmin.AutomatedBackupPolicy{RetentionPeriod: "604800s", Frequency: "86400s"}, nil
	}
	locationsSet := cmd.Flags().Changed("automated-backup-locations")
	keepHot := s.flagBTTblRestoreAutoBackupKeepHot
	if s.flagBTTblRestoreAutoBackupRetention == "" && !locationsSet && keepHot == "" {
		return nil, nil
	}
	retention := s.flagBTTblRestoreAutoBackupRetention
	if retention == "" {
		retention = "7d"
	}
	secs, err := formatDurationForJSON(retention, "--automated-backup-retention-period")
	if err != nil {
		return nil, err
	}
	p := &bigtableadmin.AutomatedBackupPolicy{RetentionPeriod: secs}
	if keepHot != "" {
		if p.KeepHotDuration, err = formatDurationForJSON(keepHot, "--automated-backup-keep-hot-duration"); err != nil {
			return nil, err
		}
	}
	if locationsSet {
		p.Locations = s.flagBTTblRestoreAutoBackupLocations
		if len(p.Locations) == 0 {
			p.ForceSendFields = []string{"Locations"}
		}
	}
	return p, nil
}

// applyBTRestoreTableProperties sets req.Table and req.UpdateMask from the
// restored-table property flags, leaving both unset when none are given.
func (s *bigtableCmds) applyBTRestoreTableProperties(cmd *cobra.Command, req *bigtableadmin.RestoreTableRequest) error {
	table := &bigtableadmin.Table{}
	var mask []string
	switch {
	case s.flagBTTblRestoreDeletionProtection:
		table.DeletionProtection = true
		mask = append(mask, "deletion_protection")
	case s.flagBTTblRestoreNoDeletionProtection:
		table.DeletionProtection = false
		table.ForceSendFields = append(table.ForceSendFields, "DeletionProtection")
		mask = append(mask, "deletion_protection")
	}
	policy, err := s.btRestoreAutomatedBackupPolicy(cmd)
	if err != nil {
		return err
	}
	if policy != nil {
		table.AutomatedBackupPolicy = policy
		mask = append(mask, "automated_backup_policy")
	}
	if len(mask) > 0 {
		req.Table = table
		req.UpdateMask = strings.Join(mask, ",")
	}
	return nil
}
