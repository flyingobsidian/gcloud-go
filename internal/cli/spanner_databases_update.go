package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"
	spanner "google.golang.org/api/spanner/v1"
)

// --- gcloud spanner databases update flags (#2170) ---
//
// gcloud-python's GA `spanner databases update` takes exactly one of
// --[no-]enable-drop-protection, --kms-keys or --clear-kms-keys, waits for the
// operation unless --async, and (593.0.0) prints how to wait for background
// CMEK re-encryption after a KMS key change. gcloud-go keeps its
// --config-file / --update-mask form alongside.

func (s *spannerCmds) addSpDbUpdateFlags() {
	f := s.spannerDbUpdateCmd.Flags()
	f.BoolVar(&s.flagSpDbDropProtection, "enable-drop-protection", false,
		"Enable database deletion protection on this database. Use --no-enable-drop-protection to disable.")
	f.Bool("no-enable-drop-protection", false, "Disable database deletion protection on this database")
	f.StringSliceVar(&s.flagSpDbKmsKeys, "kms-keys", nil,
		"Update KMS key references for this database. Users should always provide the full set of required KMS key references.")
	f.BoolVar(&s.flagSpDbClearKmsKeys, "clear-kms-keys", false,
		"Removes all KMS key references and reverts the database to Google-managed encryption.")
	f.BoolVar(&s.flagSpDbAsync, "async", false,
		"Return immediately, without waiting for the operation in progress to complete.")
}

// spDbUpdateRequest returns the Database body and update mask for the
// update flags, with gcloud-python's errors for none or several.
func (s *spannerCmds) spDbUpdateRequest(cmd *cobra.Command, name string) (*spanner.Database, string, error) {
	changed := cmd.Flags().Changed
	dropSet := changed("enable-drop-protection") || changed("no-enable-drop-protection")
	kmsSet := changed("kms-keys")
	n := 0
	for _, set := range []bool{dropSet, kmsSet, s.flagSpDbClearKmsKeys} {
		if set {
			n++
		}
	}
	if n == 0 {
		return nil, "", errors.New("No updates requested. Need to specify at least one of --[no-]enable-drop-protection, --kms-keys, or --clear-kms-keys.")
	}
	if n > 1 {
		return nil, "", errors.New("Multiple updates requested. Please specify only one flag.")
	}
	db := &spanner.Database{Name: name}
	switch {
	case dropSet:
		db.EnableDropProtection = s.flagSpDbDropProtection && !changed("no-enable-drop-protection")
		db.ForceSendFields = []string{"EnableDropProtection"}
		return db, "enable_drop_protection", nil
	case kmsSet:
		keys := make([]string, 0, len(s.flagSpDbKmsKeys))
		for _, k := range s.flagSpDbKmsKeys {
			keys = append(keys, strings.TrimSpace(k))
		}
		db.EncryptionConfig = &spanner.EncryptionConfig{KmsKeyNames: keys}
	default:
		// --clear-kms-keys: send an explicit null encryptionConfig.
		db.NullFields = []string{"EncryptionConfig"}
	}
	return db, "encryption_config", nil
}

// spDbUpdateFlagsSet reports whether any of the update flags is set.
func spDbUpdateFlagsSet(cmd *cobra.Command) bool {
	for _, f := range []string{"enable-drop-protection", "no-enable-drop-protection", "kms-keys", "clear-kms-keys", "async"} {
		if cmd.Flags().Changed(f) {
			return true
		}
	}
	return false
}

func (s *spannerCmds) runSpDbUpdateFlags(cmd *cobra.Command, name string) error {
	db, mask, err := s.spDbUpdateRequest(cmd, name)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().Spanner(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Instances.Databases.Patch(name, db).UpdateMask(mask).Context(ctx).Do()
	if err != nil {
		return err
	}
	if s.flagSpDbAsync {
		s.spDbReencryptionNotice(s.inv.stderr, name, true)
		return emitFormattedTo(s.inv.stdout, op, s.flagSpDbFormat)
	}
	got, err := spWaitDatabaseOp(ctx, s.inv.stderr, svc, op, "Updating database.", 2*time.Second)
	if err != nil {
		return err
	}
	s.spDbReencryptionNotice(s.inv.stderr, name, false)
	return emitFormattedTo(s.inv.stdout, got, s.flagSpDbFormat)
}

// spWaitDatabaseOp waits for a database operation with gcloud's
// "<message>...done." line and returns its Database response.
func spWaitDatabaseOp(ctx context.Context, w io.Writer, svc *spanner.Service, op *spanner.Operation, message string, interval time.Duration) (*spanner.Database, error) {
	fmt.Fprintf(w, "%s...", message)
	for !op.Done {
		time.Sleep(interval)
		got, err := svc.Projects.Instances.Databases.Operations.Get(op.Name).Context(ctx).Do()
		if err != nil {
			fmt.Fprintln(w, "failed.")
			return nil, err
		}
		op = got
	}
	if op.Error != nil {
		fmt.Fprintln(w, "failed.")
		return nil, errors.New(op.Error.Message)
	}
	fmt.Fprintln(w, "done.")
	db := &spanner.Database{}
	if len(op.Response) > 0 {
		if err := json.Unmarshal(op.Response, db); err != nil {
			return nil, fmt.Errorf("unmarshaling database: %w", err)
		}
	}
	return db, nil
}

// spDbReencryptionNotice prints gcloud-python's guidance on waiting for
// background CMEK re-encryption (593.0.0) when the update changed KMS keys.
func (s *spannerCmds) spDbReencryptionNotice(w io.Writer, name string, async bool) {
	if len(s.flagSpDbKmsKeys) == 0 && !s.flagSpDbClearKmsKeys {
		return
	}
	prefix := "Database encryption configuration updated. "
	if async {
		prefix = "Encryption update request issued. "
	}
	target := "--clear-kms-keys"
	if !s.flagSpDbClearKmsKeys {
		keys := make([]string, 0, len(s.flagSpDbKmsKeys))
		for _, k := range s.flagSpDbKmsKeys {
			keys = append(keys, strings.TrimSpace(k))
		}
		target = "--kms-keys=" + strings.Join(keys, ",")
	}
	// name is projects/P/instances/I/databases/D.
	parts := strings.Split(name, "/")
	proj, inst, db := parts[1], parts[3], parts[5]
	fmt.Fprintf(w, "%sExisting data is re-encrypted in the background, which can take several hours. "+
		"To wait until re-encryption finishes, run:\n"+
		"  $ gcloud alpha spanner databases wait-for-reencryption %s --instance=%s --project=%s %s\n"+
		"Do not disable or destroy the previous KMS key(s) until re-encryption finishes. "+
		"Backups are not re-encrypted; keep the key(s) they were created with until those backups are deleted or expire.\n",
		prefix, db, inst, proj, target)
}
