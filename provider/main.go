// Copyright 2026, Pulumi Corporation.  All rights reserved.

// Command pulumi-resource-delivery declares pipelines, stages, jobs and their sources for the
// Delivery service.
package main

import (
	"context"
	"fmt"
	"os"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/common/tokens"
)

// Version is set by ldflags at release time.
var Version = "0.0.0-dev"

func main() {
	provider, err := newProvider()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := p.RunProvider(context.Background(), "delivery", Version, provider); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newProvider() (p.Provider, error) {
	config := &ProviderConfig{}
	sess := newSession()
	provider, err := infer.NewProviderBuilder().
		WithConfig(infer.Config(config)).
		WithNamespace("delivery").
		WithDisplayName("Pulumi Delivery").
		WithDescription("Define Delivery pipelines, stages, jobs and sources in a Pulumi program.").
		WithPublisher("pulumi").
		WithLicense("Apache-2.0").
		WithRepository("https://github.com/pulumi/pulumi-delivery").
		WithHomepage("https://github.com/pulumi/pulumi-delivery").
		WithKeywords("pulumi", "delivery", "category/utility", "kind/native").
		WithPluginDownloadURL("https://get.pulumi.com/releases/plugins/").
		WithLanguageMap(map[string]any{
			"nodejs": map[string]any{"packageName": "@pulumi/delivery", "respectSchemaVersion": true},
			"python": map[string]any{"packageName": "pulumi_delivery", "respectSchemaVersion": true, "pyproject": map[string]any{"enabled": true}},
			"go":     map[string]any{"importBasePath": "github.com/pulumi/pulumi-delivery/sdk/go/delivery", "generateResourceContainerTypes": true, "respectSchemaVersion": true},
			"csharp": map[string]any{"rootNamespace": "Pulumi", "respectSchemaVersion": true},
			"java":   map[string]any{"basePackage": "com.pulumi"},
		}).
		WithModuleMap(map[tokens.ModuleName]tokens.ModuleName{"provider": "index"}).
		WithResources(
			infer.Resource(&MemberRun{sess: sess}),
			infer.Resource(&Runner{}),
		).
		WithComponents(
			infer.ComponentF(notInferred[PipelineArgs, *Pipeline]),
			infer.ComponentF(notInferred[AgentArgs, *Agent]),
			infer.ComponentF(notInferred[StageArgs, *Stage]),
			infer.ComponentF(notInferred[JobArgs, *Job]),
			infer.ComponentF(notInferred[StacksArgs, *Stacks]),
			infer.ComponentF(notInferred[TerraformWorkspaceArgs, *TerraformWorkspace]),
			infer.ComponentF(notInferred[ArtifactArgs, *Artifact]),
			infer.ComponentF(notInferred[PipelineSourceArgs, *PipelineSource]),
			infer.ComponentF(notInferred[SourceArgs, *GitHubSource]),
			infer.ComponentF(notInferred[SourceArgs, *GitLabSource]),
			infer.ComponentF(notInferred[SourceArgs, *BitbucketSource]),
			infer.ComponentF(notInferred[SourceArgs, *AzureDevOpsSource]),
			infer.ComponentF(notInferred[SourceArgs, *EntireSource]),
			infer.ComponentF(notInferred[SourceArgs, *OriginSource]),
		).
		WithFunctions(
			infer.Function(Approval{}),
			infer.Function(Decision{}),
			infer.Function(HTTP{}),
			infer.Function(Manual{}),
			infer.Function(Schedule{}),
			infer.Function(AllOf{}),
			infer.Function(AnyOf{}),
		).
		Build()
	if err != nil {
		return p.Provider{}, err
	}
	provider = unknownOutputsInPreview(provider)
	provider.Construct = withDeliveryConstruct(config, sess, provider.Construct)
	cancel := provider.Cancel
	provider.Cancel = func(ctx context.Context) error {
		sess.cancel()
		if cancel == nil {
			return nil
		}
		return cancel(ctx)
	}
	provider.GetSchema = withReferences(provider.GetSchema)
	provider.DiffConfig = diffConfig
	return provider, nil
}

// diffConfig reports every change of the configuration as an update in place, so that a change of delivery:source never
// replaces the provider and the resources under it. It compares the property values: the typed configuration is one
// shared object, and reading the old state into it would leave the old source behind.
// A Configure only overwrites the fields that are present, which is safe because the engine configures a provider
// process once per update.
func diffConfig(_ context.Context, req p.DiffRequest) (p.DiffResponse, error) {
	resp := p.DiffResponse{DetailedDiff: map[string]p.PropertyDiff{}}
	for _, key := range []string{"source", "version"} {
		if !req.State.Get(key).Equals(req.Inputs.Get(key)) {
			resp.DetailedDiff[key] = p.PropertyDiff{Kind: p.Update, InputDiff: true}
			resp.HasChanges = true
		}
	}
	return resp, nil
}
