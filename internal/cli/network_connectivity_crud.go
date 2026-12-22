package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
	networkconnectivity "google.golang.org/api/networkconnectivity/v1"
)

// ncCRUD is a generic Create/Delete/Describe/List/Update binding for network
// connectivity resources. Each resource plugs API service calls in via
// closures so registerNC* only has to build the cobra subcommands.
type ncCRUD[T any] struct {
	s          *networkConnectivityCmds
	group      string
	singular   string
	// collection is the resource's collection under parentFn's parent,
	// e.g. "hubs" under projects/p/locations/global.
	collection string

	parentFn func() (string, error)

	// idParam is the create method's ID query parameter, e.g. "hubId".
	idParam string

	deleteFn func(ctx context.Context, svc *networkconnectivity.Service, name, requestID string) (*networkconnectivity.GoogleLongrunningOperation, error)
	getFn    func(ctx context.Context, svc *networkconnectivity.Service, name string) (*T, error)
	listFn   func(ctx context.Context, svc *networkconnectivity.Service, parent, pageToken, filter string) ([]*T, string, error)

	nameCol         func(*T) string
	secondaryCol    func(*T) string
	secondaryHeader string
}

func (b *ncCRUD[T]) runCreate(c *cobra.Command, args []string) error {
	parent, err := b.parentFn()
	if err != nil {
		return err
	}
	body, err := configFileBody(b.s.flagNCConfigFile)
	if err != nil {
		return err
	}
	query := url.Values{b.idParam: {args[0]}}
	if b.s.flagNCRequestID != "" {
		query.Set("requestId", b.s.flagNCRequestID)
	}
	ctx := c.Context()
	op, err := b.rawOperation(ctx, http.MethodPost, parent+"/"+b.collection, query, body)
	if err != nil {
		return fmt.Errorf("creating %s: %w", b.singular, err)
	}
	svc, err := b.s.inv.clients().NetworkConnectivity(ctx)
	if err != nil {
		return err
	}
	return b.s.ncFinishOp(ctx, svc, op, "Create "+b.singular, args[0])
}

func (b *ncCRUD[T]) runDelete(c *cobra.Command, args []string) error {
	parent, err := b.parentFn()
	if err != nil {
		return err
	}
	ctx := c.Context()
	svc, err := b.s.inv.clients().NetworkConnectivity(ctx)
	if err != nil {
		return err
	}
	name := ncChild(parent, b.collection, args[0])
	op, err := b.deleteFn(ctx, svc, name, b.s.flagNCRequestID)
	if err != nil {
		return fmt.Errorf("deleting %s: %w", b.singular, err)
	}
	return b.s.ncFinishOp(ctx, svc, op, "Delete "+b.singular, args[0])
}

func (b *ncCRUD[T]) runDescribe(c *cobra.Command, args []string) error {
	parent, err := b.parentFn()
	if err != nil {
		return err
	}
	ctx := c.Context()
	svc, err := b.s.inv.clients().NetworkConnectivity(ctx)
	if err != nil {
		return err
	}
	name := ncChild(parent, b.collection, args[0])
	got, err := b.getFn(ctx, svc, name)
	if err != nil {
		return fmt.Errorf("describing %s: %w", b.singular, err)
	}
	return emitFormattedTo(b.s.inv.stdout, got, b.s.flagNCFormat)
}

func (b *ncCRUD[T]) runList(c *cobra.Command, _ []string) error {
	parent, err := b.parentFn()
	if err != nil {
		return err
	}
	ctx := c.Context()
	svc, err := b.s.inv.clients().NetworkConnectivity(ctx)
	if err != nil {
		return err
	}
	var all []*T
	pageToken := ""
	for {
		items, next, err := b.listFn(ctx, svc, parent, pageToken, b.s.flagNCFilter)
		if err != nil {
			return fmt.Errorf("listing %s: %w", b.group, err)
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		pageToken = next
	}
	if b.s.flagNCFormat != "" {
		return emitFormattedTo(b.s.inv.stdout, all, b.s.flagNCFormat)
	}
	if b.nameCol == nil {
		return emitFormattedTo(b.s.inv.stdout, all, "")
	}
	if b.secondaryCol == nil {
		printTableHeadingTo(b.s.inv.stdout, len(all), "%-50s\n", "NAME")
		for _, it := range all {
			fmt.Fprintf(b.s.inv.stdout, "%-50s\n", b.nameCol(it))
		}
		return nil
	}
	printTableHeadingTo(b.s.inv.stdout, len(all), "%-50s %s\n", "NAME", b.secondaryHeader)
	for _, it := range all {
		fmt.Fprintf(b.s.inv.stdout, "%-50s %s\n", b.nameCol(it), b.secondaryCol(it))
	}
	return nil
}

func (b *ncCRUD[T]) runUpdate(c *cobra.Command, args []string) error {
	parent, err := b.parentFn()
	if err != nil {
		return err
	}
	body, err := configFileBody(b.s.flagNCConfigFile)
	if err != nil {
		return err
	}
	query := url.Values{}
	if mask := b.s.ncResolveMask(body); mask != "" {
		query.Set("updateMask", mask)
	}
	if b.s.flagNCRequestID != "" {
		query.Set("requestId", b.s.flagNCRequestID)
	}
	ctx := c.Context()
	name := ncChild(parent, b.collection, args[0])
	op, err := b.rawOperation(ctx, http.MethodPatch, name, query, body)
	if err != nil {
		return fmt.Errorf("updating %s: %w", b.singular, err)
	}
	svc, err := b.s.inv.clients().NetworkConnectivity(ctx)
	if err != nil {
		return err
	}
	return b.s.ncFinishOp(ctx, svc, op, "Update "+b.singular, args[0])
}

// rawOperation sends body unchanged (#2191), so fields the vendored
// networkconnectivity/v1 structs lack, such as a hub's exportPscConfig
// (gcloud-python 593.0.0), get through, and returns the operation started.
func (b *ncCRUD[T]) rawOperation(ctx context.Context, method, name string, query url.Values, body map[string]any) (*networkconnectivity.GoogleLongrunningOperation, error) {
	op := &networkconnectivity.GoogleLongrunningOperation{}
	if err := b.s.inv.rawConfigCall(ctx, "https://networkconnectivity.googleapis.com/", method, "v1/"+name, query, body, op); err != nil {
		return nil, err
	}
	return op, nil
}

// build wires the CRUD subcommands under group. hasUpdate controls whether the
// patch subcommand is exposed (some resources are create/delete/describe/list
// only).
func (b *ncCRUD[T]) build(parent *cobra.Command, group, groupShort string, scopeFlags func(...*cobra.Command), hasUpdate bool) *cobra.Command {
	g := &cobra.Command{Use: group, Short: groupShort}
	singular := b.singular

	create := &cobra.Command{
		Use: "create " + toUpperArg(singular), Short: "Create a " + singular + " from a --config-file",
		Args: cobra.ExactArgs(1), RunE: b.runCreate,
	}
	del := &cobra.Command{
		Use: "delete " + toUpperArg(singular), Short: "Delete a " + singular,
		Args: cobra.ExactArgs(1), RunE: b.runDelete,
	}
	desc := &cobra.Command{
		Use: "describe " + toUpperArg(singular), Short: "Describe a " + singular,
		Args: cobra.ExactArgs(1), RunE: b.runDescribe,
	}
	list := &cobra.Command{
		Use: "list", Short: "List " + group + " in a location",
		Args: cobra.NoArgs, RunE: b.runList,
	}
	leaves := []*cobra.Command{create, del, desc, list}
	var upd *cobra.Command
	if hasUpdate {
		upd = &cobra.Command{
			Use: "update " + toUpperArg(singular), Short: "Update a " + singular + " from a --config-file",
			Args: cobra.ExactArgs(1), RunE: b.runUpdate,
		}
		leaves = append(leaves, upd)
	}

	scopeFlags(leaves...)
	b.s.addNCFormatFlag(desc, list)
	b.s.addNCFilterFlag(list)
	b.s.addNCCreateConfigFlag(create)
	if upd != nil {
		b.s.addNCUpdateConfigFlag(upd)
		b.s.addNCAsyncFlag(create, del, upd)
		b.s.addNCRequestIDFlag(create, del, upd)
	} else {
		b.s.addNCAsyncFlag(create, del)
		b.s.addNCRequestIDFlag(create, del)
	}

	g.AddCommand(leaves...)
	parent.AddCommand(g)
	return g
}
