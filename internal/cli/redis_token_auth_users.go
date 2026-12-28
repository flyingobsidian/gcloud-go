package cli

import (
	"fmt"
	"io"
	"path"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	redis "google.golang.org/api/redis/v1"
)

// --- gcloud redis clusters token-auth commands (GA in gcloud-python 591.0.0, #2165) ---
//
// create-token-auth-user, token-auth-users {list,describe,delete,
// create-auth-token} and token-auth-users auth-tokens {list,describe,delete}.
// gcloud-go's earlier add-token-auth-user (--user) is kept.

// redisTokenAuthCmds holds one invocation's token-auth command flags.
type redisTokenAuthCmds struct {
	s *redisCmds

	region, cluster, user, format string
	async                         bool
}

func (s *redisCmds) registerRedisTokenAuth(clusters *cobra.Command) {
	t := &redisTokenAuthCmds{s: s}
	region := func(c *cobra.Command) {
		c.Flags().StringVar(&t.region, "region", "", "Region of the Redis cluster (required)")
		_ = c.MarkFlagRequired("region")
	}
	cluster := func(c *cobra.Command) {
		c.Flags().StringVar(&t.cluster, "cluster", "", "Redis cluster (required)")
		_ = c.MarkFlagRequired("cluster")
	}
	user := func(c *cobra.Command) {
		c.Flags().StringVar(&t.user, "token-auth-user", "", "Token auth user (required)")
		_ = c.MarkFlagRequired("token-auth-user")
	}
	async := func(c *cobra.Command) {
		c.Flags().BoolVar(&t.async, "async", false, "Return the long-running operation without waiting")
	}
	format := func(c *cobra.Command) {
		c.Flags().StringVar(&t.format, "format", "", "Output format")
	}

	createUser := &cobra.Command{
		Use: "create-token-auth-user CLUSTER", Short: "Create a token auth user for a Redis cluster",
		Args: cobra.ExactArgs(1), RunE: t.runCreateUser,
	}
	region(createUser)
	user(createUser)
	async(createUser)
	clusters.AddCommand(createUser)

	users := &cobra.Command{Use: "token-auth-users", Short: "Manage token auth users of a Redis cluster"}
	usersList := &cobra.Command{
		Use: "list", Short: "List token auth users of a Redis cluster in a region",
		Args: cobra.NoArgs, RunE: t.runUsersList,
	}
	usersDescribe := &cobra.Command{
		Use: "describe TOKEN_AUTH_USER", Short: "Show metadata for a Memorystore for Redis Cluster token auth user",
		Args: cobra.ExactArgs(1), RunE: t.runUsersDescribe,
	}
	usersDelete := &cobra.Command{
		Use: "delete TOKEN_AUTH_USER", Short: "Delete a Memorystore for Redis Cluster token auth user",
		Args: cobra.ExactArgs(1), RunE: t.runUsersDelete,
	}
	createToken := &cobra.Command{
		Use: "create-auth-token USER", Short: "Create an auth token for a token auth user of a Redis cluster",
		Args: cobra.ExactArgs(1), RunE: t.runCreateToken,
	}
	for _, c := range []*cobra.Command{usersList, usersDescribe, usersDelete, createToken} {
		region(c)
		cluster(c)
		format(c)
	}
	async(usersDelete)
	async(createToken)
	users.AddCommand(usersList, usersDescribe, usersDelete, createToken)

	tokens := &cobra.Command{Use: "auth-tokens", Short: "Manage auth tokens of a Redis cluster token auth user"}
	tokensList := &cobra.Command{
		Use: "list", Short: "List auth tokens of a token auth user",
		Args: cobra.NoArgs, RunE: t.runTokensList,
	}
	tokensDescribe := &cobra.Command{
		Use: "describe AUTH_TOKEN", Short: "Show metadata for a Memorystore for Redis Cluster auth token",
		Args: cobra.ExactArgs(1), RunE: t.runTokensDescribe,
	}
	tokensDelete := &cobra.Command{
		Use: "delete AUTH_TOKEN", Short: "Delete a Memorystore for Redis Cluster auth token",
		Args: cobra.ExactArgs(1), RunE: t.runTokensDelete,
	}
	for _, c := range []*cobra.Command{tokensList, tokensDescribe, tokensDelete} {
		region(c)
		cluster(c)
		user(c)
		format(c)
	}
	async(tokensDelete)
	tokens.AddCommand(tokensList, tokensDescribe, tokensDelete)
	users.AddCommand(tokens)
	clusters.AddCommand(users)
}

// clusterName returns the cluster resource name for id (or --cluster).
func (t *redisTokenAuthCmds) clusterName(id string) (string, error) {
	project, err := t.s.inv.project()
	if err != nil {
		return "", err
	}
	return redisClusterName(id, project, t.region), nil
}

// userName returns the token auth user resource name for id under --cluster.
func (t *redisTokenAuthCmds) userName(id string) (string, error) {
	if strings.HasPrefix(id, "projects/") {
		return id, nil
	}
	c, err := t.clusterName(t.cluster)
	if err != nil {
		return "", err
	}
	return c + "/tokenAuthUsers/" + id, nil
}

// tokenName returns the auth token resource name for id under
// --cluster/--token-auth-user.
func (t *redisTokenAuthCmds) tokenName(id string) (string, error) {
	if strings.HasPrefix(id, "projects/") {
		return id, nil
	}
	u, err := t.userName(t.user)
	if err != nil {
		return "", err
	}
	return u + "/authTokens/" + id, nil
}

func (t *redisTokenAuthCmds) runCreateUser(cmd *cobra.Command, args []string) error {
	name, err := t.clusterName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.Clusters.AddTokenAuthUser(name, &redis.AddTokenAuthUserRequest{TokenAuthUser: t.user}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("creating token auth user: %w", err)
	}
	return t.s.redisFinishOp(ctx, svc, op, "Create token auth user", t.user, t.async)
}

func (t *redisTokenAuthCmds) runUsersList(cmd *cobra.Command, args []string) error {
	parent, err := t.clusterName(t.cluster)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	var all []*redis.TokenAuthUser
	err = svc.Projects.Locations.Clusters.TokenAuthUsers.List(parent).Context(ctx).
		Pages(ctx, func(r *redis.ListTokenAuthUsersResponse) error {
			all = append(all, r.TokenAuthUsers...)
			return nil
		})
	if err != nil {
		return fmt.Errorf("listing token auth users: %w", err)
	}
	if t.format != "" {
		return emitFormattedTo(t.s.inv.stdout, redisNonNil(all), t.format)
	}
	rows := make([]map[string]any, 0, len(all))
	for _, u := range all {
		rows = append(rows, map[string]any{"tokenAuthUserName": path.Base(u.Name), "state": u.State})
	}
	return redisEmitTable(t.s.inv.stdout, t.s.inv.stderr, rows, "table(tokenAuthUserName,state)")
}

func (t *redisTokenAuthCmds) runUsersDescribe(cmd *cobra.Command, args []string) error {
	name, err := t.userName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.Clusters.TokenAuthUsers.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing token auth user: %w", err)
	}
	return emitFormattedTo(t.s.inv.stdout, got, t.format)
}

func (t *redisTokenAuthCmds) runUsersDelete(cmd *cobra.Command, args []string) error {
	name, err := t.userName(args[0])
	if err != nil {
		return err
	}
	msg := fmt.Sprintf("You are about to delete token auth user [%s] in [%s].\nAny associated data will be lost.",
		path.Base(name), t.region)
	if err := t.s.inv.promptContinue(msg, ""); err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.Clusters.TokenAuthUsers.Delete(name).Force(true).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting token auth user: %w", err)
	}
	return t.s.redisFinishOp(ctx, svc, op, "Delete token auth user", path.Base(name), t.async)
}

func (t *redisTokenAuthCmds) runCreateToken(cmd *cobra.Command, args []string) error {
	name, err := t.userName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.Clusters.TokenAuthUsers.AddAuthToken(name, &redis.AddAuthTokenRequest{}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("creating auth token: %w", err)
	}
	return t.s.redisFinishOp(ctx, svc, op, "Create auth token", path.Base(name), t.async)
}

func (t *redisTokenAuthCmds) runTokensList(cmd *cobra.Command, args []string) error {
	parent, err := t.userName(t.user)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	var all []*redis.AuthToken
	err = svc.Projects.Locations.Clusters.TokenAuthUsers.AuthTokens.List(parent).Context(ctx).
		Pages(ctx, func(r *redis.ListAuthTokensResponse) error {
			all = append(all, r.AuthTokens...)
			return nil
		})
	if err != nil {
		return fmt.Errorf("listing auth tokens: %w", err)
	}
	if t.format != "" {
		return emitFormattedTo(t.s.inv.stdout, redisNonNil(all), t.format)
	}
	// createTime:sort=1 in gcloud-python's table.
	sort.SliceStable(all, func(i, j int) bool { return all[i].CreateTime < all[j].CreateTime })
	rows := make([]map[string]any, 0, len(all))
	for _, a := range all {
		rows = append(rows, map[string]any{"authTokenName": path.Base(a.Name), "token": a.Token, "createTime": a.CreateTime, "state": a.State})
	}
	return redisEmitTable(t.s.inv.stdout, t.s.inv.stderr, rows,
		"table(authTokenName,token,createTime,state)")
}

func (t *redisTokenAuthCmds) runTokensDescribe(cmd *cobra.Command, args []string) error {
	name, err := t.tokenName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.Clusters.TokenAuthUsers.AuthTokens.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing auth token: %w", err)
	}
	return emitFormattedTo(t.s.inv.stdout, got, t.format)
}

func (t *redisTokenAuthCmds) runTokensDelete(cmd *cobra.Command, args []string) error {
	name, err := t.tokenName(args[0])
	if err != nil {
		return err
	}
	msg := fmt.Sprintf("You are about to delete auth token [%s] in [%s].", path.Base(name), t.region)
	if err := t.s.inv.promptContinue(msg, ""); err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := t.s.inv.clients().Redis(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.Clusters.TokenAuthUsers.AuthTokens.Delete(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting auth token: %w", err)
	}
	return t.s.redisFinishOp(ctx, svc, op, "Delete auth token", path.Base(name), t.async)
}

// redisNonNil returns s, or an empty slice for nil, so empty lists render as
// [] rather than null.
func redisNonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// redisEmitTable prints rows with format, or "Listed 0 items." to errW.
func redisEmitTable(w, errW io.Writer, rows []map[string]any, format string) error {
	if len(rows) == 0 {
		_, err := fmt.Fprintln(errW, "Listed 0 items.")
		return err
	}
	return emitFormattedTo(w, rows, format)
}
