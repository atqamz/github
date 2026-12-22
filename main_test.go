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
