// Copyright 2026, Pulumi Corporation. All rights reserved.

package main

import (
	"context"

	"github.com/pulumi/pulumi-go-provider/infer"
)

type RunnerArgs struct {
	// Pool is also the ID of this resource, so a change replaces the resource.
	Pool string `pulumi:"pool" provider:"replaceOnChanges"`
}
type Runner struct{}

func validateRunner(a RunnerArgs) error { return required("pool", a.Pool) }
func (*Runner) WireDependencies(f infer.FieldSelector, _ *RunnerArgs, state *resourceState[RunnerArgs]) {
	wireRefKnown(f, state)
}
func (*Runner) Create(_ context.Context, r infer.CreateRequest[RunnerArgs]) (infer.CreateResponse[resourceState[RunnerArgs]], error) {
	out, err := createResource(r.Inputs.Pool, "runner", r.Inputs, validateRunner)
	out.Output.Ref = r.Inputs.Pool
	return out, err
}
func (*Runner) Update(_ context.Context, r infer.UpdateRequest[RunnerArgs, resourceState[RunnerArgs]]) (infer.UpdateResponse[resourceState[RunnerArgs]], error) {
	out, err := updateResource(r.Inputs.Pool, "runner", r.Inputs, validateRunner)
	out.Output.Ref = r.Inputs.Pool
	return out, err
}
