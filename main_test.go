package main

import (
	"strings"
	"sync"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type recorder struct {
	mu        sync.Mutex
	resources []pulumi.MockResourceArgs
}

func (r *recorder) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.resources = append(r.resources, args)
	return args.Name, args.Inputs, nil
}

func (r *recorder) Call(pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return resource.PropertyMap{}, nil
}

func TestArchivedRepoIgnoresEveryInput(t *testing.T) {
	mocks := &recorder{}
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		for _, s := range repos {
			if err := s.apply(ctx, false); err != nil {
				return err
			}
		}
		return nil
	}, pulumi.WithMocks("github-config", "test", mocks))
	if err != nil {
		t.Fatal(err)
	}

	archived := map[string]bool{}
	for _, s := range repos {
		archived[s.Name] = s.Archived
	}

	checked := 0
	for _, r := range mocks.resources {
		name := r.Name
		for _, suffix := range []string{"-alerts", "-workflow-permissions", "-dependabot-security-updates", "-default-branch"} {
			name = strings.TrimSuffix(name, suffix)
		}
		ignored := map[string]bool{}
		for _, p := range r.RegisterRPC.GetIgnoreChanges() {
			ignored[p] = true
		}
		if !archived[name] {
			if len(ignored) > 0 {
				t.Errorf("%s is live but ignores changes", r.Name)
			}
			continue
		}
		checked++
		for k := range r.Inputs {
			if !ignored[string(k)] {
				t.Errorf("%s does not ignore %s", r.Name, k)
			}
		}
	}
	if checked != 5 {
		t.Errorf("checked %d archived resources, want 5", checked)
	}
}

func TestPrivateAndSquashOnlyRows(t *testing.T) {
	mocks := &recorder{}
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		for _, s := range []spec{{Name: "open"}, {Name: "closed", Private: true, SquashOnly: true}} {
			if err := s.apply(ctx, false); err != nil {
				return err
			}
		}
		return nil
	}, pulumi.WithMocks("github-config", "test", mocks))
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]resource.PropertyMap{}
	for _, r := range mocks.resources {
		got[r.Name] = r.Inputs
	}

	for _, name := range []string{"open-default-branch", "open-dependabot-security-updates"} {
		if _, ok := got[name]; !ok {
			t.Errorf("%s is missing", name)
		}
	}
	for _, name := range []string{"closed-default-branch", "closed-dependabot-security-updates"} {
		if _, ok := got[name]; ok {
			t.Errorf("private repo declares %s", name)
		}
	}
	if !got["open"]["allowMergeCommit"].BoolValue() {
		t.Error("open does not allow merge commits")
	}
	if got["closed"]["allowMergeCommit"].BoolValue() {
		t.Error("squash-only repo allows merge commits")
	}
}

func TestKeptSettingsRow(t *testing.T) {
	mocks := &recorder{}
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		s := spec{Name: "kept", NoMainGuard: true, NoAutoMerge: true, NoUpdateBranch: true, KeepBranches: true}
		return s.apply(ctx, false)
	}, pulumi.WithMocks("github-config", "test", mocks))
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]resource.PropertyMap{}
	for _, r := range mocks.resources {
		got[r.Name] = r.Inputs
	}

	if _, ok := got["kept-default-branch"]; ok {
		t.Error("kept declares a main guard")
	}
	for _, key := range []resource.PropertyKey{"allowAutoMerge", "allowUpdateBranch", "deleteBranchOnMerge"} {
		if got["kept"][key].BoolValue() {
			t.Errorf("kept turns %s on", key)
		}
	}
}

func TestHandDeclaresEveryRuleset(t *testing.T) {
	mocks := &recorder{}
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		for _, s := range repos {
			if s.Name == "hand" {
				return s.apply(ctx, false)
			}
		}
		return nil
	}, pulumi.WithMocks("github-config", "test", mocks))
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]resource.PropertyMap{}
	for _, r := range mocks.resources {
		got[r.Name] = r.Inputs
	}

	for name, refs := range map[string]int{"hand-default-branch": 2, "hand-media-branch": 1, "hand-next-merge-gate": 1} {
		inputs, ok := got[name]
		if !ok {
			t.Errorf("%s is missing", name)
			continue
		}
		include := inputs["conditions"].ObjectValue()["refName"].ObjectValue()["includes"].ArrayValue()
		if len(include) != refs {
			t.Errorf("%s includes %d refs, want %d", name, len(include), refs)
		}
	}
	if !got["hand"]["hasDiscussions"].BoolValue() {
		t.Error("hand has discussions off")
	}
}
