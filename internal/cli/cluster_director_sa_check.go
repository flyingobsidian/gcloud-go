package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	crmv1 "google.golang.org/api/cloudresourcemanager/v1"
	"google.golang.org/api/googleapi"
)

// Best-effort warnings for over-privileged cluster service accounts, as
// gcloud-python's cluster_director/clusters/_service_account_check.py
// (596.0.0) prints them on clusters create and update (#2355).

// cdIsOverScopedRoleName reports whether role is one of the predefined roles
// that grant far more access than cluster VMs need.
func cdIsOverScopedRoleName(role string) bool {
	switch role {
	case "roles/editor", "roles/owner", "roles/admin", "roles/writer", "roles/viewer", "roles/reader",
		"roles/iam.securityAdmin", "roles/iam.serviceAccountKeyAdmin", "roles/iam.serviceAccountUser",
		"roles/iam.serviceAccountTokenCreator":
		return true
	}
	return false
}

// cdOverScopedRolePattern matches roles/*.admin, roles/*.editor,
// roles/*.owner and their camelCase forms (roles/compute.instanceAdmin),
// optionally versioned (roles/compute.instanceAdmin.v1).
var cdOverScopedRolePattern = regexp.MustCompile(
	`^roles/[^/]+\.(admin|editor|owner|[A-Za-z0-9]*(Admin|Editor|Owner))(\.v\d+)?$`)

// cdRecommendedRoles are the roles cluster VMs need.
const cdRecommendedRoles = "roles/logging.logWriter, roles/monitoring.metricWriter, roles/storage.objectUser"

var cdDefaultComputeSAPattern = regexp.MustCompile(`^\d+-compute@developer\.gserviceaccount\.com$`)

// cdCRMTimeout bounds each Resource Manager call: the check must never delay
// the command for long.
const cdCRMTimeout = 10 * time.Second

func cdIsOverScopedRole(role string) bool {
	return cdIsOverScopedRoleName(role) || cdOverScopedRolePattern.MatchString(role)
}

// cdProject returns P from projects/P/locations/L/clusters/C.
func cdProject(name string) string {
	parts := strings.Split(name, "/")
	if len(parts) > 1 {
		return parts[1]
	}
	return ""
}

func cdJoinSorted(items []string) string {
	sorted := append([]string(nil), items...)
	sort.Strings(sorted)
	return strings.Join(sorted, ", ")
}

func (s *clusterDirectorCmds) cdWarnDefaultServiceAccount(project, email string, components []string, reason string) {
	account := ""
	if email != "" {
		account = " [" + email + "]"
	}
	fmt.Fprintf(s.inv.stderr, "WARNING: %s The %s of this cluster will use the Compute Engine default service account%s, "+
		"which may have the roles/editor role on project [%s]. Anyone with access to the cluster's VMs can act with that "+
		"service account's permissions. Consider using a dedicated service account with only the roles %s "+
		"(set serviceAccount.email).\n", reason, cdJoinSorted(components), account, project, cdRecommendedRoles)
}

// cdWarnServiceAccounts is WarnOnOverPrivilegedServiceAccounts: usages maps
// cluster components to their service account email ("" for the Compute
// Engine default). No error here fails the command.
func (s *clusterDirectorCmds) cdWarnServiceAccounts(ctx context.Context, project string, usages map[string]string) {
	if len(usages) == 0 {
		return
	}
	var crm *crmv1.Service
	crmClient := func() (*crmv1.Service, error) {
		if crm != nil {
			return crm, nil
		}
		var err error
		crm, err = s.inv.clients().CloudResourceManagerV1(ctx)
		return crm, err
	}
	defaultEmail := ""
	for _, email := range usages {
		if email != "" {
			continue
		}
		number := project
		if strings.Trim(project, "0123456789") != "" {
			number = ""
			if svc, err := crmClient(); err == nil {
				cctx, cancel := context.WithTimeout(ctx, cdCRMTimeout)
				if p, err := svc.Projects.Get(project).Context(cctx).Do(); err == nil {
					number = fmt.Sprint(p.ProjectNumber)
				}
				cancel()
			}
		}
		if number != "" {
			defaultEmail = number + "-compute@developer.gserviceaccount.com"
		}
		break
	}
	var unresolved []string
	byEmail := map[string][]string{}
	for component, email := range usages {
		if email == "" {
			email = defaultEmail
		}
		if email == "" {
			unresolved = append(unresolved, component)
			continue
		}
		byEmail[strings.ToLower(email)] = append(byEmail[strings.ToLower(email)], component)
	}
	if len(unresolved) > 0 {
		s.cdWarnDefaultServiceAccount(project, "", unresolved,
			"Could not look up the project number to check service accounts.")
	}
	if len(byEmail) == 0 {
		return
	}
	emails := make([]string, 0, len(byEmail))
	for email := range byEmail {
		emails = append(emails, email)
	}
	sort.Strings(emails)

	svc, err := crmClient()
	if err != nil {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, cdCRMTimeout)
	defer cancel()
	policy, err := svc.Projects.GetIamPolicy(project, &crmv1.GetIamPolicyRequest{
		Options: &crmv1.GetPolicyOptions{RequestedPolicyVersion: 3},
	}).Context(cctx).Do()
	if err != nil {
		var gerr *googleapi.Error
		if errors.As(err, &gerr) && gerr.Code == http.StatusForbidden {
			for _, email := range emails {
				if cdDefaultComputeSAPattern.MatchString(email) {
					s.cdWarnDefaultServiceAccount(project, email, byEmail[email],
						fmt.Sprintf("Could not check the IAM policy of project [%s].", project))
				}
			}
		}
		return
	}
	for _, email := range emails {
		member := "serviceaccount:" + email
		roleSet := map[string]bool{}
		for _, b := range policy.Bindings {
			// Conditional bindings are usually resource-scoped or time-bound.
			if b.Role == "" || b.Condition != nil || !cdIsOverScopedRole(b.Role) {
				continue
			}
			for _, m := range b.Members {
				if strings.ToLower(m) == member {
					roleSet[b.Role] = true
				}
			}
		}
		if len(roleSet) == 0 {
			continue
		}
		roles := make([]string, 0, len(roleSet))
		for r := range roleSet {
			roles = append(roles, r)
		}
		fmt.Fprintf(s.inv.stderr, "WARNING: Service account [%s] (used by the %s of this cluster) has over-privileged roles "+
			"on project [%s]: %s. Anyone with access to the cluster's VMs can act with these permissions. Consider using a "+
			"dedicated service account with only the roles %s.\n",
			email, cdJoinSorted(byEmail[email]), project, cdJoinSorted(roles), cdRecommendedRoles)
	}
}
