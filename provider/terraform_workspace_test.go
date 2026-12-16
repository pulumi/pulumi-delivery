// Copyright 2026, Pulumi Corporation. All rights reserved.

package main

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi/pkg/v3/resource/stack"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource/config"
	"github.com/pulumi/pulumi/sdk/v3/go/property"
)

func terraformWorkspaceRequest(dryRun bool) p.ConstructRequest {
	return p.ConstructRequest{
		Urn:          urnOf(typeTerraformWorkspace, "network"),
		Organization: "org",
		DryRun:       dryRun,
		Inputs: property.NewMap(map[string]property.Value{
			"stage":            reference(typeStage, "dev"),
			"workspace":        property.New("tf-workspaces_network"),
			"source":           reference("delivery:index:GitHubSource", "code"),
			"workingDirectory": property.New("network"),
			"variables":        property.New(property.NewMap(map[string]property.Value{"environment": property.New("prod")})),
			"timeout":          property.New("30m"),
		}),
	}
}

func TestTerraformWorkspaceDeclaration(t *testing.T) {
	service := newFakeService(t)
	server := newServer(t)

	_, err := server.Construct(terraformWorkspaceRequest(false))
	require.NoError(t, err)

	declarations := service.declared()
	require.Len(t, declarations, 1)
	d := declarations[0]
	assert.Equal(t, typeTerraformWorkspace, d["type"])
	assert.Equal(t, string(urnOf(typeTerraformWorkspace, "network")), d["urn"])

	inputs, err := stack.DeserializeProperties(d["inputs"].(map[string]any), config.NewErrorCrypter("no ciphertext"))
	require.NoError(t, err)
	// The service reads the fields as the user wrote them; the workspace name gains the organization, as the stack of
	// a Stacks entry does.
	assert.Equal(t, "org/tf-workspaces_network", inputs["workspace"].StringValue(), "the workspace is qualified with the organization")
	assert.Equal(t, "network", inputs["workingDirectory"].StringValue())
	assert.Equal(t, "prod", inputs["variables"].ObjectValue()["environment"].StringValue())
	assert.Equal(t, float64(1800), inputs["timeout"].NumberValue(), "the service reads the timeout in seconds")
}

func TestTerraformWorkspaceSendsNothingInAPreview(t *testing.T) {
	service := newFakeService(t)
	server := newServer(t)

	_, err := server.Construct(terraformWorkspaceRequest(true))
	require.NoError(t, err)

	assert.Empty(t, service.requests)
}

func TestTerraformWorkspaceRegistersOneChildWithNoEntry(t *testing.T) {
	newFakeService(t)
	var children []property.Map

	_, err := newServerCapturing(t, &children).Construct(terraformWorkspaceRequest(false))
	require.NoError(t, err)

	require.Len(t, children, 1)
	child := children[0]
	assert.Equal(t, string(urnOf(typeTerraformWorkspace, "network")), child.Get("member").AsString())
	_, hasEntry := child.GetOk("entry")
	assert.False(t, hasEntry, "a Terraform workspace member has no entry")
	childInputs := child.Get("declaration").AsMap().Get("inputs").AsMap()
	assert.Equal(t, "org/tf-workspaces_network", childInputs.Get("workspace").AsString())
	assert.Equal(t, "30m", childInputs.Get("timeout").AsString(), "the component keeps the duration the user wrote")
}

func TestTerraformWorkspaceOutputsDependOnItsChild(t *testing.T) {
	newFakeService(t)
	server := newServer(t)

	resp, err := server.Construct(terraformWorkspaceRequest(false))
	require.NoError(t, err)

	child := urnOf(typeTerraformWorkspace+"$"+typeMemberRun, "network")
	_, hasChildURN := resp.State.GetOk("childUrn")
	assert.False(t, hasChildURN, "the child URN is not a public output")
	assert.Contains(t, resp.State.Get("outputs").Dependencies(), child)
}

func TestTerraformWorkspaceOutputsAreSecretOnlyWhenOneIsSecret(t *testing.T) {
	for _, secret := range []bool{false, true} {
		newFakeService(t)
		server := childOutputsServer(t, func(string) property.Map { return outputsWith(secret) })
		resp, err := server.Construct(terraformWorkspaceRequest(false))
		require.NoError(t, err)
		outputs := resp.State.Get("outputs")
		assert.Equal(t, secret, outputs.Secret(), "secret output: %v", secret)
		assert.Equal(t, "https://x", outputs.AsMap().Get("url").AsString())
	}
}

func TestTerraformWorkspaceDeclaresItsServicePrincipal(t *testing.T) {
	service := newFakeService(t)
	server := newServer(t)

	request := terraformWorkspaceRequest(false)
	request.Inputs = request.Inputs.Set("servicePrincipal", property.New(property.NewMap(map[string]property.Value{
		"teamName": property.New("platform"),
	})))
	_, err := server.Construct(request)
	require.NoError(t, err)

	declarations := service.declared()
	require.Len(t, declarations, 1)
	inputs, err := stack.DeserializeProperties(declarations[0]["inputs"].(map[string]any), config.NewErrorCrypter("no ciphertext"))
	require.NoError(t, err)
	_, declared := inputs["servicePrincipal"]
	assert.False(t, declared, "the service reads team, not the servicePrincipal object")
	assert.Equal(t, "platform", inputs["team"].StringValue())
}

func TestTerraformWorkspaceValidation(t *testing.T) {
	newFakeService(t)
	server := newServer(t)
	construct := func(change func(property.Map) property.Map) error {
		request := terraformWorkspaceRequest(true)
		request.Inputs = change(request.Inputs)
		_, err := server.Construct(request)
		return err
	}
	same := func(inputs property.Map) property.Map { return inputs }

	require.NoError(t, construct(same))
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Delete("workspace")
	}), "workspace is required")
	for _, bad := range []string{"s", "_s", "p_", "tf-workspaces/network", "a/b/c_d"} {
		require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
			return inputs.Set("workspace", property.New(bad))
		}), fmt.Sprintf("workspace must be the Terraform workspace name project_stack, not %q", bad), bad)
	}
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Delete("source")
	}), "source is required and must be a resource")
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Set("source", reference(typeJob, "build"))
	}), "source must be one of")
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Set("stage", reference(typeJob, "build"))
	}), "stage must be one of [delivery:index:Stage], not delivery:index:Job")
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Delete("workingDirectory")
	}), "workingDirectory is required")
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Set("workingDirectory", property.New("network").WithSecret(true))
	}), "workingDirectory cannot be secret")
	for _, bad := range []property.Value{
		property.New(3.0),
		property.New(true),
		property.New(property.NewArray([]property.Value{property.New("a")})),
	} {
		require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
			return inputs.Set("variables", property.New(property.NewMap(map[string]property.Value{
				"environment": property.New("prod"),
				"replicas":    bad,
			})))
		}), "variables.replicas must be a string")
	}
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Set("variables", property.New("environment=prod"))
	}), "variables must be a map of strings")
	// An unknown variable value passes, like any unknown input.
	require.NoError(t, construct(func(inputs property.Map) property.Map {
		return inputs.Set("variables", property.New(property.NewMap(map[string]property.Value{
			"environment": property.New(property.Computed),
		})))
	}))
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Set("timeout", property.New("3m"))
	}), "timeout must be a duration from 5m to 24h")
	require.ErrorContains(t, construct(func(inputs property.Map) property.Map {
		return inputs.Set("servicePrincipal", property.New(property.NewMap(map[string]property.Value{
			"userId": property.New("u"), "teamName": property.New("t"),
		})))
	}), "servicePrincipal takes userId or teamName, not both")
	// Unknown inputs pass: a preview may not know them yet.
	require.NoError(t, construct(func(inputs property.Map) property.Map {
		for _, name := range []string{"stage", "workspace", "source", "workingDirectory", "variables", "timeout"} {
			inputs = inputs.Set(name, property.New(property.Computed))
		}
		return inputs
	}))

	request := terraformWorkspaceRequest(true)
	request.ResourceHooks = &p.ResourceHooksBinding{OnError: []string{"retry"}}
	_, err := server.Construct(request)
	require.EqualError(t, err, "Delivery resources do not support error hooks. Use a retry or a new run.")
}

func TestSchemaOfTheTerraformWorkspace(t *testing.T) {
	resp, err := newServer(t).GetSchema(p.GetSchemaRequest{})
	require.NoError(t, err)
	var schema struct {
		Resources map[string]struct {
			Inputs     map[string]json.RawMessage `json:"inputProperties"`
			Required   []string                   `json:"requiredInputs"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"resources"`
	}
	require.NoError(t, json.Unmarshal([]byte(resp.Schema), &schema))
	workspace, ok := schema.Resources[typeTerraformWorkspace]
	require.True(t, ok)

	assert.JSONEq(t, `{"$ref":"#/resources/delivery:index:Stage"}`, stripDescription(t, workspace.Inputs["stage"]))
	var source struct {
		OneOf []map[string]string `json:"oneOf"`
	}
	require.NoError(t, json.Unmarshal(workspace.Inputs["source"], &source))
	assert.Len(t, source.OneOf, len(sourceTypes), "the source is one of the source resources")
	assert.JSONEq(t, `{"type":"string"}`, stripDescription(t, workspace.Inputs["timeout"]))
	assert.JSONEq(t, `{"$ref":"#/types/delivery:index:PipelineServicePrincipal"}`,
		stripDescription(t, workspace.Inputs["servicePrincipal"]))
	assert.ElementsMatch(t, []string{"stage", "workspace", "source", "workingDirectory"}, workspace.Required)

	// What a Terraform run cannot honor is not in the schema.
	for _, name := range []string{"environment", "image", "preRunCommands", "runner"} {
		assert.NotContains(t, workspace.Inputs, name)
	}
	assert.Contains(t, workspace.Properties, "outputs")
	assert.NotContains(t, workspace.Properties, "childUrn")
}
