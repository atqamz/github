package main

import (
	"slices"
	"strings"

	"github.com/pulumi/pulumi-github/sdk/v6/go/github"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		adopt := strings.Fields(strings.ReplaceAll(config.Get(ctx, "adopt"), ",", " "))

		for _, s := range repos {
			if err := s.apply(ctx, slices.Contains(adopt, s.Name)); err != nil {
				return err
			}
		}
		return nil
	})
}

// apply declares one repository, its dependabot alert switch and, for a public
// repository, the ruleset that keeps its default branch from being force-pushed
// or deleted, plus any in Rulesets. adopt switches the repository, its alert
// switch and each ruleset that carries an id from create to import, for the
// first run against a repo that already exists. It is set per repo, from the
// comma-separated adopt config, so a run does not re-import repos already in
// state.
func (s spec) apply(ctx *pulumi.Context, adopt bool) error {
	visibility := "public"
	if s.Private {
		visibility = "private"
	}

	opts := []pulumi.ResourceOption{pulumi.Protect(true)}
	if adopt {
		opts = append(opts, pulumi.Import(pulumi.ID(s.Name)))
	}

	args := &github.RepositoryArgs{
		Name:        pulumi.String(s.Name),
		Description: pulumi.String(s.Description),
		HomepageUrl: pulumi.String(s.Homepage),
		Topics:      pulumi.ToStringArray(s.Topics),
		Visibility:  pulumi.String(visibility),

		HasIssues:      pulumi.Bool(!s.NoIssues),
		HasDiscussions: pulumi.Bool(s.Discussions),
		HasWiki:        pulumi.Bool(false),
		HasProjects:    pulumi.Bool(false),

		AllowMergeCommit:    pulumi.Bool(!s.SquashOnly),
		AllowSquashMerge:    pulumi.Bool(true),
		AllowRebaseMerge:    pulumi.Bool(false),
		AllowAutoMerge:      pulumi.Bool(!s.NoAutoMerge),
		AllowUpdateBranch:   pulumi.Bool(!s.NoUpdateBranch),
		DeleteBranchOnMerge: pulumi.Bool(!s.KeepBranches),

		ArchiveOnDestroy: pulumi.Bool(true),
	}
	if s.Archived {
		args.Archived = pulumi.Bool(true)
		opts = append(opts, pulumi.IgnoreChanges([]string{
			"name", "description", "homepageUrl", "topics", "visibility",
			"hasIssues", "hasDiscussions", "hasWiki", "hasProjects",
			"allowMergeCommit", "allowSquashMerge", "allowRebaseMerge", "allowAutoMerge", "allowUpdateBranch",
			"deleteBranchOnMerge", "archiveOnDestroy", "archived",
		}))
	}

	repo, err := github.NewRepository(ctx, s.Name, args, opts...)
	if err != nil {
		return err
	}

	alertOpts := []pulumi.ResourceOption{pulumi.Parent(repo)}
	if adopt {
		alertOpts = append(alertOpts, pulumi.Import(pulumi.ID(s.Name)))
	}

	if s.Archived {
		alertOpts = append(alertOpts, pulumi.IgnoreChanges([]string{"repository", "enabled"}))
	}

	_, err = github.NewRepositoryVulnerabilityAlerts(ctx, s.Name+"-alerts", &github.RepositoryVulnerabilityAlertsArgs{
		Repository: repo.Name,
		Enabled:    pulumi.Bool(true),
	}, alertOpts...)
	if err != nil {
		return err
	}

	workflowOpts := []pulumi.ResourceOption{pulumi.Parent(repo)}
	if s.Archived {
		workflowOpts = append(workflowOpts, pulumi.IgnoreChanges([]string{"repository", "defaultWorkflowPermissions", "canApprovePullRequestReviews"}))
	}

	_, err = github.NewWorkflowRepositoryPermissions(ctx, s.Name+"-workflow-permissions", &github.WorkflowRepositoryPermissionsArgs{
		Repository:                   repo.Name,
		DefaultWorkflowPermissions:   pulumi.String("read"),
		CanApprovePullRequestReviews: pulumi.Bool(s.CanApprovePRs),
	}, workflowOpts...)
	if err != nil {
		return err
	}

	// Private repos report this as unavailable: automated security fixes need
	// Advanced Security, which is not on a personal plan.
	if !s.Private {
		dependabotOpts := []pulumi.ResourceOption{pulumi.Parent(repo)}
		if s.Archived {
			dependabotOpts = append(dependabotOpts, pulumi.IgnoreChanges([]string{"repository", "enabled"}))
		}

		_, err = github.NewRepositoryDependabotSecurityUpdates(ctx, s.Name+"-dependabot-security-updates", &github.RepositoryDependabotSecurityUpdatesArgs{
			Repository: repo.Name,
			Enabled:    pulumi.Bool(!s.NoDependabotSecurityUpdates),
		}, dependabotOpts...)
		if err != nil {
			return err
		}
	}

	if s.Private {
		return nil
	}

	rules := &github.RepositoryRulesetRulesArgs{
		Deletion:       pulumi.Bool(true),
		NonFastForward: pulumi.Bool(true),
	}
	if s.RequirePR {
		rules.PullRequest = &github.RepositoryRulesetRulesPullRequestArgs{
			RequiredApprovingReviewCount: pulumi.Int(0),
			AllowedMergeMethods:          pulumi.StringArray{pulumi.String("squash")},
		}
	}

	guard := ruleset{
		Resource: "default-branch",
		Name:     "main guard",
		ID:       s.RulesetID,
		Include:  append([]string{"~DEFAULT_BRANCH"}, s.ExtraGuardRefs...),
		Rules:    rules,
	}
	rulesets := append([]ruleset{guard}, s.Rulesets...)
	if s.NoMainGuard {
		rulesets = s.Rulesets
	}
	for _, r := range rulesets {
		rulesetOpts := []pulumi.ResourceOption{pulumi.Parent(repo)}
		if adopt && r.ID != "" {
			rulesetOpts = append(rulesetOpts, pulumi.Import(pulumi.ID(s.Name+":"+r.ID)))
		}

		if s.Archived {
			rulesetOpts = append(rulesetOpts, pulumi.IgnoreChanges([]string{"name", "repository", "target", "enforcement", "conditions", "rules"}))
		}

		_, err = github.NewRepositoryRuleset(ctx, s.Name+"-"+r.Resource, &github.RepositoryRulesetArgs{
			Name:        pulumi.String(r.Name),
			Repository:  repo.Name,
			Target:      pulumi.String("branch"),
			Enforcement: pulumi.String("active"),
			Conditions: &github.RepositoryRulesetConditionsArgs{
				RefName: &github.RepositoryRulesetConditionsRefNameArgs{
					Includes: pulumi.ToStringArray(r.Include),
					Excludes: pulumi.StringArray{},
				},
			},
			Rules: r.Rules,
		}, rulesetOpts...)
		if err != nil {
			return err
		}
	}
	return nil
}
