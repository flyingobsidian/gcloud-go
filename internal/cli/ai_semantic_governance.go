package cli

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	aiplatform "google.golang.org/api/aiplatform/v1"
	"google.golang.org/api/googleapi"
)

// --- gcloud ai semantic-governance-policies /
//     gcloud ai semantic-governance-policy-engine (#1748) ---
//
// Vertex AI Semantic Governance surface. Ports the GA promotion shipped in
// gcloud-python 581.0.0 (both command groups moved from beta to GA), plus the
// `semantic-governance-policy-engine deprovision` command added in 574.0.0
// and re-affirmed at 581.0.0. Backed by the v1 aiplatform service; the
// v1beta1 discovery document does not yet expose SemanticGovernance* in the
// Go SDK, so gcloud-go does not currently ship a beta alias.
//
// `--agent-response-denial-message` on create/update (#1899) ports the
// 587.0.0 addition that sets agentResponseCustomization.denialMessage.
// `--ignore-conflicts` and the conflict check report (#2317) port 596.0.0.

const aiSGPDenialMessageMask = "agentResponseCustomization.denialMessage"

func (s *aiCmds) initAiSemanticGovernance() {
	policyCmds := []*cobra.Command{
		s.aiSGPCreateCmd, s.aiSGPDeleteCmd, s.aiSGPDescribeCmd, s.aiSGPListCmd, s.aiSGPUpdateCmd,
	}
	engineCmds := []*cobra.Command{s.aiSGPEDeprovisionCmd}

	for _, c := range append(policyCmds, engineCmds...) {
		c.Flags().StringVar(&s.flagAISGPRegion, "region", "", "Region for the semantic governance resource (required)")
		_ = c.MarkFlagRequired("region")
		c.Flags().StringVar(&s.flagAISGPFormat, "format", "", "Output format")
	}

	s.aiSGPCreateCmd.Flags().StringVar(&s.flagAISGPConfigFile, "config-file", "",
		"Path to a YAML/JSON file with the SemanticGovernancePolicy body (required)")
	_ = s.aiSGPCreateCmd.MarkFlagRequired("config-file")
	s.aiSGPCreateCmd.Flags().StringVar(&s.flagAISGPPolicyID, "policy-id", "",
		"Caller-supplied policy ID (required)")
	_ = s.aiSGPCreateCmd.MarkFlagRequired("policy-id")

	s.aiSGPUpdateCmd.Flags().StringVar(&s.flagAISGPConfigFile, "config-file", "",
		"Path to a YAML/JSON file with the SemanticGovernancePolicy patch body")
	s.aiSGPUpdateCmd.Flags().StringVar(&s.flagAISGPUpdateMask, "update-mask", "",
		"Comma-separated list of fields to update (defaults to every populated field)")

	for _, c := range []*cobra.Command{s.aiSGPCreateCmd, s.aiSGPUpdateCmd} {
		c.Flags().StringVar(&s.flagAISGPDenialMessage, "agent-response-denial-message", "",
			"Sets agent_response_customization.denial_message on the policy: a custom message shown to the end user when the policy denies a request. Max 1000 characters.")
	}
	s.aiSGPCreateCmd.Flags().BoolVar(&s.flagAISGPIgnoreConflicts, "ignore-conflicts", false,
		"Save the policy without checking it for conflicts with other policies on its agent. Without this flag, "+
			"a policy that the check finds conflicting isn't saved, and the command shows the conflicts. "+
			"Use it after reviewing the conflicts.")
	s.aiSGPUpdateCmd.Flags().BoolVar(&s.flagAISGPIgnoreConflicts, "ignore-conflicts", false,
		"Save the change without checking the policy for conflicts with other policies on its agent. Without this flag, "+
			"the check runs when the update changes the natural language constraint, MCP tools or agent, "+
			"and a change that the check finds conflicting isn't saved.")

	s.aiSGPListCmd.Flags().Int64Var(&s.flagAISGPPageSize, "page-size", 0, "Maximum results per page")

	s.aiSGPCmd.AddCommand(policyCmds...)
	s.aiSGPECmd.AddCommand(engineCmds...)
	s.aiCmd.AddCommand(s.aiSGPCmd, s.aiSGPECmd)
}

func (s *aiCmds) aiSGPParent() (string, error) { return s.aiParent(s.flagAISGPRegion) }

func (s *aiCmds) aiSGPName(id string) (string, error) {
	parent, err := s.aiSGPParent()
	if err != nil {
		return "", err
	}
	return aiChild("semanticGovernancePolicies", id, parent), nil
}

func (s *aiCmds) runAISGPCreate(cmd *cobra.Command, args []string) error {
	parent, err := s.aiSGPParent()
	if err != nil {
		return err
	}
	body := &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{}
	if err := loadYAMLOrJSONInto(s.flagAISGPConfigFile, body); err != nil {
		return err
	}
	if cmd.Flags().Changed("agent-response-denial-message") {
		aiSGPSetDenialMessage(body, s.flagAISGPDenialMessage)
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().AIPlatform(ctx, s.flagAISGPRegion)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.SemanticGovernancePolicies.Create(parent, body).
		SemanticGovernancePolicyId(s.flagAISGPPolicyID).Context(ctx).Do(s.aiSGPCallOptions()...)
	if err != nil {
		return fmt.Errorf("creating semantic governance policy: %w", err)
	}
	if err := s.aiSGPReportPolicyAnalysis(op, s.flagAISGPPolicyID); err != nil {
		return err
	}
	fmt.Fprintf(s.inv.stderr, "Create request issued for semantic governance policy [%s] (operation: %s).\n",
		s.flagAISGPPolicyID, op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagAISGPFormat)
}

func (s *aiCmds) runAISGPDelete(cmd *cobra.Command, args []string) error {
	name, err := s.aiSGPName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().AIPlatform(ctx, s.flagAISGPRegion)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.SemanticGovernancePolicies.Delete(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting semantic governance policy: %w", err)
	}
	fmt.Fprintf(s.inv.stderr, "Delete request issued for semantic governance policy [%s] (operation: %s).\n",
		args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagAISGPFormat)
}

func (s *aiCmds) runAISGPDescribe(cmd *cobra.Command, args []string) error {
	name, err := s.aiSGPName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().AIPlatform(ctx, s.flagAISGPRegion)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.SemanticGovernancePolicies.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing semantic governance policy: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagAISGPFormat)
}

func (s *aiCmds) runAISGPList(cmd *cobra.Command, args []string) error {
	parent, err := s.aiSGPParent()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().AIPlatform(ctx, s.flagAISGPRegion)
	if err != nil {
		return err
	}
	var all []*aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy
	pageToken := ""
	for {
		call := svc.Projects.Locations.SemanticGovernancePolicies.List(parent).Context(ctx)
		if s.flagAISGPPageSize > 0 {
			call = call.PageSize(s.flagAISGPPageSize)
		}
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		resp, err := call.Do()
		if err != nil {
			return fmt.Errorf("listing semantic governance policies: %w", err)
		}
		all = append(all, resp.SemanticGovernancePolicies...)
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}
	return emitFormattedTo(s.inv.stdout, all, s.flagAISGPFormat)
}

func (s *aiCmds) runAISGPUpdate(cmd *cobra.Command, args []string) error {
	name, err := s.aiSGPName(args[0])
	if err != nil {
		return err
	}
	denialSet := cmd.Flags().Changed("agent-response-denial-message")
	if s.flagAISGPConfigFile == "" && !denialSet {
		return fmt.Errorf("at least one of --config-file or --agent-response-denial-message must be specified")
	}
	body := &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{}
	if s.flagAISGPConfigFile != "" {
		if err := loadYAMLOrJSONInto(s.flagAISGPConfigFile, body); err != nil {
			return err
		}
	}
	mask := s.flagAISGPUpdateMask
	if mask == "" {
		mask = aiSGPUpdateMaskFor(body, denialSet)
	}
	if denialSet {
		aiSGPSetDenialMessage(body, s.flagAISGPDenialMessage)
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().AIPlatform(ctx, s.flagAISGPRegion)
	if err != nil {
		return err
	}
	call := svc.Projects.Locations.SemanticGovernancePolicies.Patch(name, body).Context(ctx)
	if mask != "" {
		call = call.UpdateMask(mask)
	}
	op, err := call.Do(s.aiSGPCallOptions()...)
	if err != nil {
		return fmt.Errorf("updating semantic governance policy: %w", err)
	}
	if err := s.aiSGPReportPolicyAnalysis(op, lastPathSegment(name)); err != nil {
		return err
	}
	fmt.Fprintf(s.inv.stderr, "Update request issued for semantic governance policy [%s] (operation: %s).\n",
		args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagAISGPFormat)
}

// aiSGPSetDenialMessage sets agentResponseCustomization.denialMessage on body,
// keeping any other customization fields loaded from --config-file.
func aiSGPSetDenialMessage(body *aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy, msg string) {
	if body.AgentResponseCustomization == nil {
		body.AgentResponseCustomization = &aiplatform.GoogleCloudAiplatformV1AgentResponseCustomization{}
	}
	body.AgentResponseCustomization.DenialMessage = msg
	body.AgentResponseCustomization.ForceSendFields = append(
		body.AgentResponseCustomization.ForceSendFields, "DenialMessage")
}

// aiSGPUpdateMaskFor derives the default update mask from the populated
// fields of the --config-file body, adding the nested denial-message path when
// --agent-response-denial-message is set. Paths are sorted, as in
// gcloud-python's set_semantic_governance_policy hook.
func aiSGPUpdateMaskFor(body *aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy, denialSet bool) string {
	fields := nonEmptyJSONFields(body)
	if denialSet && !slices.Contains(fields, "agentResponseCustomization") {
		fields = append(fields, aiSGPDenialMessageMask)
	}
	slices.Sort(fields)
	return joinMask(fields)
}

// aiSGPEName returns the fixed engine resource name for a region. The engine
// is a singleton per (project, location) in the aiplatform v1 discovery
// document.
func (s *aiCmds) aiSGPEName() (string, error) {
	parent, err := s.aiSGPParent()
	if err != nil {
		return "", err
	}
	return parent + "/semanticGovernancePolicyEngine", nil
}

func (s *aiCmds) runAISGPEDeprovision(cmd *cobra.Command, args []string) error {
	name, err := s.aiSGPEName()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().AIPlatform(ctx, s.flagAISGPRegion)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.SemanticGovernancePolicyEngine.Deprovision(name,
		&aiplatform.GoogleCloudAiplatformV1DeprovisionSemanticGovernancePolicyEngineRequest{}).
		Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deprovisioning semantic governance policy engine: %w", err)
	}
	fmt.Fprintf(s.inv.stderr, "Deprovision request issued for semantic governance policy engine (operation: %s).\n",
		op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagAISGPFormat)
}

// aiSGPConflictsFoundReason is the ErrorInfo reason of the error that fails a
// create or update operation when the conflict check finds a CONFLICT.
const aiSGPConflictsFoundReason = "SEMANTIC_GOVERNANCE_POLICY_CONFLICTS_FOUND"

// aiSGPCallOptions sends --ignore-conflicts as the ignoreConflicts query
// parameter, which the vendored aiplatform client does not expose.
func (s *aiCmds) aiSGPCallOptions() []googleapi.CallOption {
	if !s.flagAISGPIgnoreConflicts {
		return nil
	}
	return []googleapi.CallOption{googleapi.QueryParameter("ignoreConflicts", "true")}
}

// aiSGPFinding is one finding of the operation metadata's policyAnalysis.
type aiSGPFinding struct {
	Type             string `json:"type"`
	Reason           string `json:"reason"`
	Explanation      string `json:"explanation"`
	InvolvedPolicies []struct {
		SemanticGovernancePolicy string `json:"semanticGovernancePolicy"`
		DryRun                   bool   `json:"dryRun"`
	} `json:"involvedPolicies"`
}

// format is gcloud-python's _format_finding: the finding's type, the other
// policies involved, and its reason and explanation.
func (f aiSGPFinding) format(policyID string) string {
	var others []string
	for _, p := range f.InvolvedPolicies {
		name := lastPathSegment(p.SemanticGovernancePolicy)
		if name != "" && name != policyID {
			if p.DryRun {
				name += " (dry run)"
			}
			others = append(others, name)
		}
	}
	typ := f.Type
	if typ == "" {
		typ = "FINDING_TYPE_UNSPECIFIED"
	}
	line := "  " + typ
	if len(others) > 0 {
		line += " with [" + strings.Join(others, ", ") + "]"
	}
	lines := []string{line}
	if f.Reason != "" {
		lines = append(lines, "    Reason: "+f.Reason)
	}
	if f.Explanation != "" {
		lines = append(lines, "    Explanation: "+f.Explanation)
	}
	return strings.Join(lines, "\n")
}

// aiSGPReportPolicyAnalysis is gcloud-python's _report_policy_analysis: the
// server returns a create or update operation already done, with the
// conflict check's result in its metadata. A CONFLICT fails the operation
// and nothing is saved, so this returns an error listing the findings; other
// findings, and a failed check, are logged as warnings.
func (s *aiCmds) aiSGPReportPolicyAnalysis(op *aiplatform.GoogleLongrunningOperation, policyID string) error {
	if op == nil || !op.Done {
		return nil
	}
	var meta struct {
		PolicyAnalysis struct {
			State    string         `json:"state"`
			Findings []aiSGPFinding `json:"findings"`
			Error    struct {
				Message string `json:"message"`
			} `json:"error"`
		} `json:"policyAnalysis"`
	}
	if len(op.Metadata) > 0 {
		_ = json.Unmarshal(op.Metadata, &meta)
	}
	analysis := meta.PolicyAnalysis
	var conflicts, others []aiSGPFinding
	for _, f := range analysis.Findings {
		if f.Type == "CONFLICT" {
			conflicts = append(conflicts, f)
		} else {
			others = append(others, f)
		}
	}

	if op.Error != nil {
		found := false
		for _, d := range op.Error.Details {
			var detail struct {
				Reason string `json:"reason"`
			}
			if json.Unmarshal(d, &detail) == nil && detail.Reason == aiSGPConflictsFoundReason {
				found = true
			}
		}
		if !found {
			return nil
		}
		lines := []string{fmt.Sprintf("Policy [%s] wasn't saved: it conflicts with other policies on its agent.", policyID)}
		for _, f := range conflicts {
			lines = append(lines, f.format(policyID))
		}
		if len(others) > 0 {
			lines = append(lines, "Other findings, which don't block the save:")
			for _, f := range others {
				lines = append(lines, f.format(policyID))
			}
		}
		lines = append(lines, "To save it anyway, run the command again with --ignore-conflicts.")
		return &verbatimError{msg: strings.Join(lines, "\n")}
	}

	if len(analysis.Findings) > 0 {
		formatted := make([]string, len(analysis.Findings))
		for i, f := range analysis.Findings {
			formatted[i] = f.format(policyID)
		}
		s.inv.logWarning(fmt.Sprintf("Policy [%s] was saved with these findings from the conflict check:\n%s",
			policyID, strings.Join(formatted, "\n")))
	}
	if analysis.State == "FAILED" {
		msg := analysis.Error.Message
		if msg == "" {
			msg = "the check failed."
		}
		s.inv.logWarning(fmt.Sprintf("Policy [%s] was saved without a conflict check: %s", policyID, msg))
	}
	return nil
}
