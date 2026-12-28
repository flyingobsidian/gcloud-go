package cli

import (
	"github.com/spf13/cobra"
	firestore "google.golang.org/api/firestore/v1"
)

// --- firestore databases update data access flags (#2342) ---
//
// gcloud-python 595.0.0 adds --[no-]enable-firestore-data-access,
// --[no-]enable-mongodb-compatible-data-access and --[no-]enable-realtime-updates
// to `firestore databases update` (flags.yaml). Each sets one Database enum
// field and adds it to the update mask; with any of them --config-file is
// optional.

// fsDBDataAccessFlag is one tri-state data access flag.
type fsDBDataAccessFlag struct {
	name, field, help string
	on, off           string
	set               func(*firestore.GoogleFirestoreAdminV1Database, string)
}

func fsDBDataAccessFlags() []fsDBDataAccessFlag {
	return []fsDBDataAccessFlag{
		{
			name: "enable-mongodb-compatible-data-access", field: "mongodbCompatibleDataAccessMode",
			help: "If set to true, the Firestore database will be updated to enable MongoDB Compatible API Data Access. " +
				"You can disable this feature via --no-enable-mongodb-compatible-data-access.",
			on: "DATA_ACCESS_MODE_ENABLED", off: "DATA_ACCESS_MODE_DISABLED",
			set: func(db *firestore.GoogleFirestoreAdminV1Database, v string) { db.MongodbCompatibleDataAccessMode = v },
		},
		{
			name: "enable-firestore-data-access", field: "firestoreDataAccessMode",
			help: "If set to true, the Firestore database will be updated to enable Firestore API Data Access. " +
				"You can disable this feature via --no-enable-firestore-data-access.",
			on: "DATA_ACCESS_MODE_ENABLED", off: "DATA_ACCESS_MODE_DISABLED",
			set: func(db *firestore.GoogleFirestoreAdminV1Database, v string) { db.FirestoreDataAccessMode = v },
		},
		{
			name: "enable-realtime-updates", field: "realtimeUpdatesMode",
			help: "If set to true, the Firestore database will be updated to enable Realtime Updates. " +
				"You can disable this feature via --no-enable-realtime-updates.",
			on: "REALTIME_UPDATES_MODE_ENABLED", off: "REALTIME_UPDATES_MODE_DISABLED",
			set: func(db *firestore.GoogleFirestoreAdminV1Database, v string) { db.RealtimeUpdatesMode = v },
		},
	}
}

func (g *firestoreCmds) addFSDBDataAccessFlags() {
	c := g.fsDBUpdateCmd
	names := []string{"config-file"}
	for _, f := range fsDBDataAccessFlags() {
		c.Flags().Bool(f.name, false, f.help)
		c.Flags().Bool("no-"+f.name, false, "")
		_ = c.Flags().MarkHidden("no-" + f.name)
		c.MarkFlagsMutuallyExclusive(f.name, "no-"+f.name)
		names = append(names, f.name, "no-"+f.name)
	}
	c.MarkFlagsOneRequired(names...)
}

// applyFSDBDataAccessFlags sets the fields of the flags given on cmd on db and
// returns their update-mask paths.
func applyFSDBDataAccessFlags(cmd *cobra.Command, db *firestore.GoogleFirestoreAdminV1Database) []string {
	var paths []string
	for _, f := range fsDBDataAccessFlags() {
		switch {
		case cmd.Flags().Changed(f.name):
			if v, _ := cmd.Flags().GetBool(f.name); v {
				f.set(db, f.on)
			} else {
				f.set(db, f.off)
			}
		case cmd.Flags().Changed("no-" + f.name):
			if v, _ := cmd.Flags().GetBool("no-" + f.name); v {
				f.set(db, f.off)
			} else {
				f.set(db, f.on)
			}
		default:
			continue
		}
		paths = append(paths, f.field)
	}
	return paths
}
