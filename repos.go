package main

import (
	"github.com/pulumi/pulumi-github/sdk/v6/go/github"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type ruleset struct {
	Resource string
	Name     string
	ID       string
	Include  []string
	Rules    *github.RepositoryRulesetRulesArgs
}

// spec is one managed repository. Everything the baseline in apply() already
// sets is deliberately absent here, so a row carries only what is unique to
// that repo. Zero values mean: public, issue tracker on, no homepage, no
// topics, no pre-existing ruleset.
type spec struct {
	Name        string
	Description string
	Homepage    string
	Topics      []string
	Private     bool
	NoIssues    bool
	Archived    bool
	SquashOnly  bool
	Discussions bool

	// RequirePR additionally bars direct pushes to the default branch, so
	// changes have to arrive as a squash-merged pull request.
	RequirePR bool

	// CanApprovePRs lets Actions open and approve pull requests, which only a
	// repo running a release-bot workflow needs.
	CanApprovePRs bool

	// NoDependabotSecurityUpdates turns off automated security fix PRs, for a
	// repo where dependabot's fetcher cannot work.
	NoDependabotSecurityUpdates bool

	NoMainGuard    bool
	NoAutoMerge    bool
	NoUpdateBranch bool
	KeepBranches   bool

	// RulesetID is the numeric id of a branch ruleset that already exists on
	// GitHub. Set it so the adopt run takes that ruleset over instead of
	// creating a second one alongside it.
	RulesetID string

	ExtraGuardRefs []string
	Rulesets       []ruleset
}

var repos = []spec{
	{
		Name:        "atqamz",
		Description: "Config files for my GitHub profile.",
		Homepage:    "https://github.com/atqamz",
		Topics:      []string{"config", "github-config"},
		NoIssues:    true,
	},
	{
		Name:        "atqamz_pub",
		Description: "personal dump",
		Homepage:    "https://atqamz.com",
		RulesetID:   "20353915",
	},
	{
		Name:        "github",
		Description: "Personal GitHub repo config-as-code (Pulumi + Go)",
	},
	{
		Name:        "hawa",
		Description: "Privacy-first period tracking app for Indonesian women",
		Private:     true,
	},
	{
		Name:     "omanixy",
		Archived: true,
	},
	{
		Name:    "password-store",
		Private: true,
	},
	{
		Name:        "rucika",
		Description: "Portable isolated personal research agent for Telegram/WhatsApp",
		Private:     true,
	},
	{
		Name:           "hand",
		Description:    "Things getting out of hand? You may need second `hand`.",
		Topics:         []string{"agent-orchestration", "android", "claude-code", "codex", "coding-agents", "git-worktree", "opencode", "parallel-agents"},
		SquashOnly:     true,
		Discussions:    true,
		RequirePR:      true,
		CanApprovePRs:  true,
		RulesetID:      "19698130",
		ExtraGuardRefs: []string{"refs/heads/main"},
		Rulesets: []ruleset{
			{
				Resource: "media-branch",
				Name:     "media branch append-only",
				ID:       "27163025",
				Include:  []string{"refs/heads/blob"},
				Rules: &github.RepositoryRulesetRulesArgs{
					Deletion:       pulumi.Bool(true),
					NonFastForward: pulumi.Bool(true),
				},
			},
			{
				Resource: "next-merge-gate",
				Name:     "next merge gate",
				ID:       "24031211",
				Include:  []string{"~DEFAULT_BRANCH"},
				Rules: &github.RepositoryRulesetRulesArgs{
					PullRequest: &github.RepositoryRulesetRulesPullRequestArgs{
						RequiredApprovingReviewCount:   pulumi.Int(0),
						RequiredReviewThreadResolution: pulumi.Bool(true),
						AllowedMergeMethods:            pulumi.StringArray{pulumi.String("squash")},
					},
					RequiredStatusChecks: &github.RepositoryRulesetRulesRequiredStatusChecksArgs{
						RequiredChecks: github.RepositoryRulesetRulesRequiredStatusChecksRequiredCheckArray{
							&github.RepositoryRulesetRulesRequiredStatusChecksRequiredCheckArgs{
								Context:       pulumi.String("[CI] Gate"),
								IntegrationId: pulumi.Int(15368),
							},
							&github.RepositoryRulesetRulesRequiredStatusChecksRequiredCheckArgs{
								Context:       pulumi.String("[Android] Gate"),
								IntegrationId: pulumi.Int(15368),
							},
						},
					},
				},
			},
		},
	},
	{
		Name:        "peer",
		Description: "You code. `peer` keeps up.",
		RulesetID:   "20353917",
	},
	{
		Name:                        "universe",
		Description:                 "My universe",
		SquashOnly:                  true,
		NoDependabotSecurityUpdates: true,
	},
	{
		Name:        "vault",
		Description: "private encrypted credentials companion to atqamz/universe",
		Private:     true,
	},
	{
		Name:        "nestora",
		Description: "Mobile-first planner PWA for a couple's wedding, household and routines on Cloudflare Workers",
		Homepage:    "https://nestora.atqamz.com",
		Private:     true,
		SquashOnly:  true,
	},
	{
		Name:           "ainaani",
		NoMainGuard:    true,
		NoAutoMerge:    true,
		NoUpdateBranch: true,
		KeepBranches:   true,
	},
	{
		Name:           "fdroid-repo",
		Description:    "F-Droid repository for Hand's Android app",
		NoMainGuard:    true,
		NoAutoMerge:    true,
		NoUpdateBranch: true,
		KeepBranches:   true,
	},
	{
		Name:           "gw",
		Description:    "Profile-aware Google Workspace CLI for humans and agents.",
		CanApprovePRs:  true,
		NoMainGuard:    true,
		NoAutoMerge:    true,
		NoUpdateBranch: true,
		KeepBranches:   true,
	},
	{
		Name:           "homebrew-repo",
		Description:    "Homebrew tap for Hand's hand CLI (brew install atqamz/repo/hand)",
		NoMainGuard:    true,
		NoAutoMerge:    true,
		NoUpdateBranch: true,
		KeepBranches:   true,
	},
	{
		Name:           "isitopen",
		SquashOnly:     true,
		NoMainGuard:    true,
		NoAutoMerge:    true,
		NoUpdateBranch: true,
	},
	{
		Name:           "sfx14-gpu",
		Description:    "Power and D3cold control for the dGPU in the Acer Swift X 14 (SFX14-72G)",
		NoMainGuard:    true,
		NoAutoMerge:    true,
		NoUpdateBranch: true,
		KeepBranches:   true,
	},
	{
		Name:           "unity-ci-cd",
		NoMainGuard:    true,
		NoAutoMerge:    true,
		NoUpdateBranch: true,
		KeepBranches:   true,
	},
}
