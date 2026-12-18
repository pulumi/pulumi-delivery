// Copyright 2026, Pulumi Corporation. All rights reserved.

package main

import "github.com/pulumi/pulumi-go-provider/infer"

func (r *Runner) Annotate(a infer.Annotator) {
	a.Describe(r, "Selects the pool that runs the work of a member or the pipeline program.")
}

func (r *RunnerArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Pool selection.")
	a.Describe(&r.Pool, "Pool name. The resource returns it unchanged as ref.")
}

func (r *Agent) Annotate(a infer.Annotator) {
	a.Describe(r, "Declares a structured Neo agent member of a Delivery stage. Delivery starts one invocation for each release after the stage and member dependencies are ready.")
}

func (r *AgentArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Structured Neo agent member settings.")
	a.Describe(&r.Stage, "Stage that contains this agent member.")
	a.Describe(&r.AgentDefinitionID, "Required Custom Agent definition ID. The invocation runs with that agent's saved role, integrations, and instructions.")
	a.Describe(&r.Prompt, "The single user message sent to the agent for each release.")
	a.Describe(&r.ResponseSchema, "JSON Schema the final agent response must satisfy.")
}

func (r *Rule) Annotate(a infer.Annotator) {
	a.Describe(r, "Rule that a release must pass to enter a stage. A rule can contain other rules, up to three levels deep.")
	a.Describe(&r.Kind, "Kind of the rule. Valid values are approval, decision, http, manual, schedule, all, and any.")
	a.Describe(&r.Name, "Rule name. Omit it to let Delivery assign one.")
	a.Describe(&r.Approvers, "Pulumi usernames or team names in the organization. If the list is empty, anyone with the pipeline:approve permission on the pipeline stack can approve.")
	a.Describe(&r.Count, "Number of approvals required. If you omit it or set it to zero, one approval is required. Applies to approval rules.")
	a.Describe(&r.URL, "URL to call. Required for http rules. It must use https, contain no credentials, be at most 2048 bytes and point to a public address. Redirects are not followed.")
	a.Describe(&r.Method, "HTTP request method. Valid values are GET, POST, PUT, PATCH, and HEAD. The default is GET.")
	a.Describe(&r.Headers, "HTTP request headers: at most 50 and 8 KiB in total, each name once. Delivery refuses headers that the client sets itself, such as Host, Content-Length and Transfer-Encoding. Secret values stay secret.")
	a.Describe(&r.Body, "HTTP request body, at most 16 KiB. A secret value stays secret.")
	a.Describe(&r.SuccessExpression, "CEL expression that decides whether the gate passes. It must return a boolean. It can use `status` (the HTTP status code), `headers` (response header names in lower case) and `body` (the parsed JSON, or the text when the body is not JSON), for example `status == 200 && body.status == \"ok\"`. At most 1024 bytes. A field that the response lacks keeps the gate waiting; guard optional fields with `has()`. Required for http rules.")
	a.Describe(&r.Interval, "Time between HTTP requests, as a Go duration, such as 30s. Use a whole number of seconds. The minimum is 10 seconds and the maximum is 1 hour. The default is 30s. A check can come later when Pulumi Cloud is busy.")
	a.Describe(&r.RequestTimeout, "Time allowed for each HTTP request, as a Go duration, such as 10s. Use a whole number of seconds from 1 to 20, and at most the interval. The default is 10s.")
	a.Describe(&r.Timeout, "How long the gate may wait in total, counted from when the gate opens for a run, as a Go duration, such as 24h. Use a whole number of seconds from 1m to 168h (7 days), and at least the interval. The default is 24h. When the time passes without a check passing, the run fails.")
	a.Describe(&r.Cron, "Cron expression of a schedule rule. Required for schedule rules. It is a standard cron expression: five fields (minute hour day-of-month month day-of-week) or a descriptor such as `@daily`, for example `0 15 * * 1-5`. It is evaluated in UTC. It must not fire more often than every 5 minutes, and it must fire at some time. The provider checks this at preview. It must not be a secret.")
	a.Describe(&r.Rules, "Child rules for all and any rules. At least one is required.")
	a.Describe(&r.Description, "Text for the person who continues a manual gate, for example what to check first.")
	a.Describe(&r.Questions, "Named judgments and their deterministic risk thresholds for a decision rule.")
	a.Describe(&r.Context, "Optional JSON-like context for a decision rule. Delivery rejects secret values and limits its encoded size to 16 KiB. Do not use it for credentials or other secrets.")
}

func (r *Decision) Annotate(a infer.Annotator) {
	a.Describe(r, `Builds a decision rule for the when property of a Stage. When the stage contains stacks, Delivery resolves their current previews from the run, then evaluates the named judgments with its configured decision engine. The engine cannot approve a deployment by itself: Delivery applies the risk threshold of every question.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

new delivery.Stage("prod", {
    pipeline,
    from: [dev],
    when: delivery.decision({
        questions: {
            unsafe: {
                instructions: "Does preview.value describe an unsafe change?",
                maximumRisk: 0.05,
            },
        },
    }),
});
`+"```")
}

func (r *DecisionArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Decision rule settings.")
	a.Describe(&r.Name, "Rule name. Omit it to let Delivery assign one.")
	a.Describe(&r.Description, "Description shown with the gate.")
	a.Describe(&r.Questions, "Named judgments. Every judgment must have instructions and a maximum risk from zero to one.")
	a.Describe(&r.Context, "Optional JSON-like context. Delivery rejects secret values and limits its encoded size to 16 KiB. It labels the context as a caller claim and does not fetch URLs or resolve credentials from it. Do not use it for credentials or other secrets.")
}

func (r *DecisionQuestion) Annotate(a infer.Annotator) {
	a.Describe(r, "One narrow judgment in a decision rule.")
	a.Describe(&r.Instructions, "Question instructions for Delivery's configured decision engine.")
	a.Describe(&r.MaximumRisk, "Largest permitted probability that the judgment is true, from zero to one.")
}

func (r *Approval) Annotate(a infer.Annotator) {
	a.Describe(r, `Builds an approval rule for the when property of a Stage. The gate waits until the required number of eligible people approve. If you omit count or set it to zero, one approval is required. Anyone eligible can approve, including the person who started the run. If you name no approvers, anyone with the pipeline:approve permission on the pipeline stack can approve. Approving needs the Approvals feature.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const prod = new delivery.Stage("prod", {
    pipeline,
    from: [dev],
    when: delivery.approval({ approvers: ["your-username"] }),
});
`+"```")
}

func (r *ApprovalArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Approval rule settings.")
	a.Describe(&r.Name, "Rule name. Omit it to let Delivery assign one.")
	a.Describe(&r.Approvers, "Pulumi usernames or team names in the organization. If the list is empty, anyone with the pipeline:approve permission on the pipeline stack can approve.")
	a.Describe(&r.Count, "Number of approvals required. If you omit it or set it to zero, one approval is required.")
}

func (r *HTTP) Annotate(a infer.Annotator) {
	a.Describe(r, `Builds an http rule for the when property of a Stage. Delivery calls the URL at an interval, and the gate passes when the success expression is true. A request error or a check that does not pass never fails the run by itself. The gate keeps waiting until a check passes or the timeout (24h by default) ends the run. You can also cancel the run. A request can repeat, so the endpoint must be safe to call more than once. The console shows the result of the last check, not the URL, headers, body or expression. Do not put secrets in the name or description, because the console shows them. See the Gates section of the guide for the expression syntax.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const prod = new delivery.Stage("prod", {
    pipeline,
    from: [dev],
    when: delivery.http({ url: "https://example.com/check", successExpression: "status == 200 && body.status == \"ok\"" }),
});
`+"```")
}

func (r *HTTPArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "HTTP rule settings.")
	a.Describe(&r.Name, "Rule name. Omit it to let Delivery assign one. The console shows the name, so do not put a secret in it.")
	a.Describe(&r.URL, "URL to call. Required. It must use https, contain no credentials, be at most 2048 bytes and point to a public address. Redirects are not followed.")
	a.Describe(&r.Method, "HTTP request method. Valid values are GET, POST, PUT, PATCH, and HEAD. The default is GET.")
	a.Describe(&r.Headers, "HTTP request headers: at most 50 and 8 KiB in total, each name once. Delivery refuses headers that the client sets itself, such as Host, Content-Length and Transfer-Encoding. Secret values stay secret.")
	a.Describe(&r.Body, "HTTP request body, at most 16 KiB. A secret value stays secret.")
	a.Describe(&r.SuccessExpression, "CEL expression that decides whether the gate passes. It must return a boolean. It can use `status` (the HTTP status code), `headers` (response header names in lower case) and `body` (the parsed JSON, or the text when the body is not JSON), for example `status == 200 && body.status == \"ok\"`. At most 1024 bytes. A field that the response lacks keeps the gate waiting; guard optional fields with `has()`. Required.")
	a.Describe(&r.Interval, "Time between HTTP requests, as a Go duration, such as 30s. Use a whole number of seconds. The minimum is 10 seconds and the maximum is 1 hour. The default is 30s. A check can come later when Pulumi Cloud is busy.")
	a.Describe(&r.RequestTimeout, "Time allowed for each HTTP request, as a Go duration, such as 10s. Use a whole number of seconds from 1 to 20, and at most the interval. The default is 10s.")
	a.Describe(&r.Timeout, "How long the gate may wait in total, counted from when the gate opens for a run, as a Go duration, such as 24h. Use a whole number of seconds from 1m to 168h (7 days), and at least the interval. The default is 24h. When the time passes without a check passing, the run fails.")
}

func (r *Manual) Annotate(a infer.Annotator) {
	a.Describe(r, `Builds a manual rule for the when property of a Stage. A manual gate waits until someone continues it. Continue it in the console or with a POST to the continue route of the gate. It works on every plan. To require named approvers, use approval(), which needs the Approvals feature.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const prod = new delivery.Stage("prod", {
    pipeline,
    from: [dev],
    when: delivery.manual({ name: "dashboards", description: "Check the dashboards before you continue." }),
});
`+"```")
}

func (r *ManualArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Manual rule settings.")
	a.Describe(&r.Name, "Rule name. If you omit it, Delivery uses manual. Names must be unique within a gate.")
	a.Describe(&r.Description, "Text for the person who continues the gate, for example what to check first.")
}

func (r *Schedule) Annotate(a infer.Annotator) {
	a.Describe(r, `Builds a schedule rule for the when property of a Stage. The rule passes at the times that the cron expression names (in UTC), for the run that waits at the gate at that moment. Combine it with other rules: in allOf() it passes at the first tick at which the other rules already pass, and inside anyOf() with a manual rule it lets a person release outside the schedule.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const prod = new delivery.Stage("prod", {
    pipeline,
    from: [staging],
    when: delivery.schedule({ cron: "0 15 * * 1-5", name: "weekday-afternoon" }),
});
`+"```")
}

func (r *ScheduleArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Schedule rule settings.")
	a.Describe(&r.Name, "Rule name. If you omit it, Delivery uses schedule. Names must be unique within a gate.")
	a.Describe(&r.Description, "Text that describes the schedule, for example why releases wait for it.")
	a.Describe(&r.Cron, "A standard cron expression: five fields (minute hour day-of-month month day-of-week) or a descriptor such as `@daily`, for example `0 15 * * 1-5`. It is evaluated in UTC. It must not fire more often than every 5 minutes, and it must fire at some time. The provider checks this at preview. It must not be a secret.")
}

func (r *AllOf) Annotate(a infer.Annotator) {
	a.Describe(r, `Builds an all rule for the when property of a Stage. The rule passes when every child rule passes.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const prod = new delivery.Stage("prod", {
    pipeline,
    from: [dev],
    when: delivery.allOfOutput({
        rules: [delivery.approvalOutput({ approvers: ["your-username"] })],
    }),
});
`+"```")
}

func (r *AnyOf) Annotate(a infer.Annotator) {
	a.Describe(r, `Builds an any rule for the when property of a Stage. The rule passes when one child rule passes.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const prod = new delivery.Stage("prod", {
    pipeline,
    from: [dev],
    when: delivery.anyOfOutput({
        rules: [delivery.approvalOutput({ approvers: ["your-username"] }), delivery.manualOutput()],
    }),
});
`+"```")
}

func (r *CombinedRuleArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Settings of an all or any rule.")
	a.Describe(&r.Name, "Rule name. Omit it to let Delivery assign one.")
	a.Describe(&r.Rules, "Child rules. At least one is required. A rule can contain other rules, up to three levels deep.")
}

func (r *Pipeline) Annotate(a infer.Annotator) {
	a.Describe(r, `Declares the pipeline. It gives the release number of the run. Set delivery:source in the stack config to tell Delivery where the program lives. A program has one Pipeline.

To register the pipeline, run pulumi delivery register on the pipeline stack. Registering starts no run.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const pipeline = new delivery.Pipeline("shop");
export const release = pipeline.releaseNumber;
`+"```")
	a.Describe(&r.ReleaseNumber, "Number of the release of the run. It is unknown during registration and preview.")
}

func (r *PipelineArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Pipeline settings.")
	a.Describe(&r.ServicePrincipal, "Service principal that the pipeline runs as. Without it, Delivery generates one for the pipeline.")
	a.Describe(&r.Runner, "Pool that runs the pipeline program.")
}

func (r *PipelineServicePrincipal) Annotate(a infer.Annotator) {
	a.Describe(r, "Service principal or team that a pipeline, a stage, a job, a Terraform workspace member or an entry of a Stacks resource runs as. pulumi delivery register adds it to the identities of the pipeline, after checking that the person who runs it holds every permission it holds. A push or a run can only use an identity that is already on that list.")
	a.Describe(&r.UserID, "ID or login of a user-defined service principal. Cannot be set together with teamName.")
	a.Describe(&r.TeamName, "Name of a team. The work runs as the team, with the roles of the team. Cannot be set together with userId.")
}

func (r *ProviderConfig) Annotate(a infer.Annotator) {
	a.Describe(&r.Source, "Location of the pipeline program, the recommended way to tell Delivery where the program lives.")
}

func (r *ProgramSource) Annotate(a infer.Annotator) {
	a.Describe(r, "Location of the pipeline program in a repository.")
	a.Describe(&r.URL, "Clone URL of the repository.")
	a.Describe(&r.Branch, "Branch that tracks the pipeline program. Omit it to let the service choose the branch.")
	a.Describe(&r.Directory, "Directory that contains the Pulumi.yaml of the pipeline, relative to the repository root. Omit it to let the service choose the directory.")
}

func (r *Stage) Annotate(a infer.Annotator) {
	a.Describe(r, `Declares a stage of the pipeline. The from stages set the order of promotion, and when adds an optional rule, such as an approval. A stage with several upstream stages waits until the same release converges in all of them.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const dev = new delivery.Stage("dev", { pipeline });
new delivery.Stage("prod", {
    pipeline,
    from: [dev],
    when: delivery.approval({ approvers: ["your-username"] }),
});
`+"```")
}

func (r *StageArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Stage settings.")
	a.Describe(&r.Pipeline, "Pipeline that the stage belongs to.")
	a.Describe(&r.From, "Upstream stages. Omit for an entry stage.")
	a.Describe(&r.When, "Optional rule that must pass before the release enters this stage.")
	a.Describe(&r.ServicePrincipal, "Service principal or team that the jobs and stacks of the stage run as, unless they name their own. Without it, they run as the pipeline.")
}

const (
	imageDoc = "Container image that the member runs in. The default is the Pulumi image. Use it to pin the Pulumi CLI or language versions, for example pulumi/pulumi-nodejs:3.272.0. The image needs bash, curl, gzip and the Pulumi CLI on PATH."

	preRunCommandsDoc = "Bash commands that run in the project directory after the dependencies are installed and before the Pulumi command or the command of the job. Each command runs as its own step, so environment changes do not carry over to the next step."
)

func (r *Image) Annotate(a infer.Annotator) {
	a.Describe(r, "Container image that a member runs in.")
	a.Describe(&r.Reference, "Image reference, for example pulumi/pulumi-nodejs:3.272.0.")
	a.Describe(&r.Credentials, "Credentials for a private registry.")
}

func (r *ImageCredentials) Annotate(a infer.Annotator) {
	a.Describe(r, "Credentials for a private registry.")
	a.Describe(&r.Username, "Registry user name.")
	a.Describe(&r.Password, "Registry password or token. It is a secret.")
}

func (r *Job) Annotate(a infer.Annotator) {
	a.Describe(r, `Declares a command that a run executes in a stage. Delivery checks out the source at the commit of the run and runs the command in directory.

A resource that is not a Delivery resource waits for the job when it uses an output of the job.

The command can read these variables: DELIVERY_RELEASE, DELIVERY_RUN, DELIVERY_STAGE, DELIVERY_COMMIT and DELIVERY_PIPELINE. To publish outputs, write a JSON object to the file that DELIVERY_OUTPUTS names. Each key is one output. The file can be at most 1 MiB. To mark an output as secret, write it as {"value": ..., "secret": true}.

If one output is secret, the whole map is secret. An output is secret when the job marks it as secret or when it contains a secret environment value.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

new delivery.Job("smoke", {
    stage: prod,
    source: code,
    directory: "delivery",
    command: "./scripts/smoke.sh",
});
`+"```")
	a.Describe(&r.Outputs, "Outputs that the command wrote. They are unknown until the job runs.")
}

func (r *JobArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Job settings.")
	a.Describe(&r.Stage, "Stage that the job runs in.")
	a.Describe(&r.Source, "VCS source to check out.")
	a.Describe(&r.Directory, "Directory to run the command in, relative to the repository root.")
	a.Describe(&r.Command, "Command to run with sh -c. To publish outputs, the command writes them to the file that DELIVERY_OUTPUTS names.")
	a.Describe(&r.Environment, "Environment variables for the command. Secret values stay secret. The names PULUMI_ACCESS_TOKEN and PULUMI_BACKEND_URL, and all names that start with DELIVERY_, are reserved.")
	a.Describe(&r.Timeout, "Maximum run time of the job, as a Go duration such as 30m. It must be from 5m to 24h in whole seconds. The default is 2h.")
	a.Describe(&r.Runner, "Pool that runs the job.")
	a.Describe(&r.Image, imageDoc)
	a.Describe(&r.PreRunCommands, preRunCommandsDoc)
	a.Describe(&r.ServicePrincipal, "Service principal or team that the job runs as. Without it, the job runs as the identity of its stage, or of the pipeline.")
}

func (r *Stacks) Annotate(a infer.Annotator) {
	a.Describe(r, `Updates one or more existing stacks in a stage. Each entry of stacks updates one target stack. Delivery checks out the source of the entry at the commit of the run and runs pulumi up on the target stack.

Create each target stack before the first run. A target stack must be an ordinary stack in the organization of the pipeline.

The entries of a group run together. They can read the new outputs of each other through stack references. The group is one unit for dependencies and retries. A resource that uses an output of one entry waits for the whole group. If one entry fails, a retry runs every entry again. Each entry uses one slot of the concurrent job limit of the organization. A group with more entries than the limit can block itself. Delivery fails it after 2 hours without progress.

If the output of one entry is secret, all outputs of the group are secret.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

new delivery.Stacks("dev", {
    stage: dev,
    stacks: {
        api: { stack: "shop-infra/dev", source: code, directory: "infra", config: { environment: "dev" } },
    },
});
`+"```")
	a.Describe(&r.Outputs, "Outputs of each entry, by entry name. They are unknown until the group runs.")
}

func (r *StacksArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Settings of a group of stacks.")
	a.Describe(&r.Stage, "Stage that the group runs in.")
	a.Describe(&r.Stacks, "Entries by name. A name can contain letters, digits, underscores and hyphens. Each entry updates one target stack.")
}

func (r *StacksEntry) Annotate(a infer.Annotator) {
	a.Describe(r, "One target stack that a Stacks resource updates.")
	a.Describe(&r.Stack, "Target stack as project/stack. It must exist before the first run, in the organization of the pipeline.")
	a.Describe(&r.Source, "VCS source to check out. The update uses the commit of the run for this source.")
	a.Describe(&r.Directory, "Directory of the stack project, relative to the repository root.")
	a.Describe(&r.Config, "Config values that Delivery sets on the target stack before the update. Values are plain strings. Delivery rejects secret values. Keep secrets in the config file of the target stack or in an ESC environment.")
	a.Describe(&r.Environment, "Environment variables for the update, for example cloud credentials. Secret values stay secret. The names PULUMI_ACCESS_TOKEN and PULUMI_BACKEND_URL, and all names that start with DELIVERY_, are reserved.")
	a.Describe(&r.Runner, "Pool that runs the update.")
	a.Describe(&r.Timeout, "Maximum run time of the update, as a Go duration such as 30m. It must be from 5m to 24h in whole seconds. The default is 2h.")
	a.Describe(&r.Image, imageDoc)
	a.Describe(&r.PreRunCommands, preRunCommandsDoc)
	a.Describe(&r.ServicePrincipal, "Service principal or team that the update of the stack runs as. Without it, the update runs as the identity of its stage, or of the pipeline.")
}

func (r *TerraformWorkspace) Annotate(a infer.Annotator) {
	a.Describe(r, `Updates an existing Terraform or OpenTofu workspace in a stage. The target stack must be a Terraform workspace with remote execution, in the organization of the pipeline. Create it before the first run.

Delivery creates a Terraform run for the workspace: it checks out the source at the commit of the run and runs Terraform in workingDirectory. The VCS settings of the workspace are not read. The variables reach the run as Terraform input variables.

A resource that is not a Delivery resource waits for the member when it uses an output of the member.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

new delivery.TerraformWorkspace("network", {
    stage: prod,
    workspace: "tf-workspaces_network",
    source: code,
    workingDirectory: "network",
    variables: { environment: "prod" },
});
`+"```")
	a.Describe(&r.Outputs, "Outputs of the workspace, by output name. They are unknown until the member runs. If one output is secret, the whole map is secret.")
}

func (r *TerraformWorkspaceArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Terraform workspace member settings.")
	a.Describe(&r.Stage, "Stage that the member runs in.")
	a.Describe(&r.Workspace, "Name of the target workspace, as the Terraform CLI names it in a cloud block: project_stack. It must be a Terraform workspace with remote execution, in the organization of the pipeline, and exist before the first run.")
	a.Describe(&r.Source, "VCS source to check out. The run uses the commit of the run for this source, never the VCS settings of the workspace.")
	a.Describe(&r.WorkingDirectory, "Directory that Terraform runs in, relative to the repository root.")
	a.Describe(&r.Variables, "Terraform input variables that Delivery sets on the run. Values are plain strings. Delivery rejects secret values. Keep secrets in the variables of the workspace.")
	a.Describe(&r.Timeout, "Maximum run time, as a Go duration such as 30m. It must be from 5m to 24h in whole seconds. The default is 2h.")
	a.Describe(&r.ServicePrincipal, "Service principal or team that the member runs as. Without it, the member runs as the identity of its stage, or of the pipeline.")
}

func (r *MemberRun) Annotate(a infer.Annotator) {
	a.Describe(r, "Internal child resource of a member such as a Job. It is not in the schema.")
}

func (r *MemberRunArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Declaration of the member that owns this resource.")
	a.Describe(&r.Organization, "Organization of the stack.")
	a.Describe(&r.Member, "URN of the member that owns this resource.")
	a.Describe(&r.Declaration, "Inputs of the member.")
}

func (r *MemberRunState) Annotate(a infer.Annotator) {
	a.Describe(r, "Result of the member.")
	a.Describe(&r.Outputs, "Outputs of the member. An output is secret only when the service marks it.")
}

func (r *GitHubSource) Annotate(a infer.Annotator) {
	a.Describe(r, `Declares a GitHub repository and branch. Members check out this source. The source locks its commit when the run first creates it, and every stage of the run gets that commit. The commit output holds this commit. It is unknown during registration and preview.

A source does not start runs unless you set trigger. Set trigger to true to start a run on every push to the branch. Set it to { paths } to start a run only when a push changes a matching file.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const code = new delivery.GitHubSource("code", {
    repository: "acme/shop",
    branch: "main",
    trigger: { paths: ["src/**", "delivery/**"] },
});
`+"```")
	a.Describe(&r.Commit, "Commit of the run for this source. It is unknown during registration and preview.")
}

func (r *GitLabSource) Annotate(a infer.Annotator) {
	a.Describe(r, "Declares a GitLab repository and branch. See GitHubSource.")
	a.Describe(&r.Commit, "Commit of the run for this source. It is unknown during registration and preview.")
}

func (r *BitbucketSource) Annotate(a infer.Annotator) {
	a.Describe(r, "Declares a Bitbucket repository and branch. See GitHubSource.")
	a.Describe(&r.Commit, "Commit of the run for this source. It is unknown during registration and preview.")
}

func (r *AzureDevOpsSource) Annotate(a infer.Annotator) {
	a.Describe(r, "Declares an Azure DevOps repository and branch. See GitHubSource.")
	a.Describe(&r.Commit, "Commit of the run for this source. It is unknown during registration and preview.")
}

func (r *EntireSource) Annotate(a infer.Annotator) {
	a.Describe(r, "Declares an Entire repository and branch. See GitHubSource.")
	a.Describe(&r.Commit, "Commit of the run for this source. It is unknown during registration and preview.")
}

func (r *OriginSource) Annotate(a infer.Annotator) {
	a.Describe(r, "Declares a Cursor Origin repository and branch. See GitHubSource. Cursor Origin push events do not list the changed files, so a trigger with paths starts a run on every push.")
	a.Describe(&r.Commit, "Commit of the run for this source. It is unknown during registration and preview.")
}

func (r *SourceArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Source settings.")
	a.Describe(&r.Repository, "Repository of the source. Use `owner/repo` on GitHub, `group/subgroup/repo` (the full path) on GitLab, `workspace/repo` on Bitbucket, `org/project/repo` on Azure DevOps, `project/repo` on Entire and `namespace/repo` on Cursor Origin. Pulumi Cloud picks the integration of the organization whose account (GitHub), group (GitLab), workspace (Bitbucket), organization and project (Azure DevOps), installation (Entire) or namespace (Cursor Origin) holds the repository.")
	a.Describe(&r.Branch, "Branch of the source.")
	a.Describe(&r.Trigger, "Starts a run when someone pushes to the branch. Set true for every push, or { paths } for pushes that change a matching file. If you omit it, the source is part of the release but never starts a run.")
}

func (r *SourceTrigger) Annotate(a infer.Annotator) {
	a.Describe(r, "Limits the pushes that start a run.")
	a.Describe(&r.Paths, "Glob patterns of changed files. A push starts a run only when it changes a file that matches one of them.")
}

func (r *PipelineSource) Annotate(a infer.Annotator) {
	a.Describe(r, `Reads the release that a stage of another pipeline in the same organization deployed. The outputs are unknown during registration and preview. If one artifact is secret, the whole map is secret.

A job cannot check out a pipeline source.

A pipeline source does not start runs unless you set trigger: true. Then each new release of the upstream stage starts a run of this pipeline.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

const platform = new delivery.PipelineSource("platform", {
    pipeline: "platform-delivery/main",
    stage: "prod",
    trigger: true,
});
const endpoint = platform.artifacts.apply(a => a["clusterEndpoint"]);
`+"```")
	a.Describe(&r.ReleaseNumber, "Number of the release that the stage of the upstream pipeline deployed.")
	a.Describe(&r.RunNumber, "Number of the run of the upstream pipeline that converged the stage.")
	a.Describe(&r.Artifacts, "Artifacts of the release, by name.")
}

func (r *PipelineSourceArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Pipeline source settings.")
	a.Describe(&r.Pipeline, "Upstream pipeline as project/stack, in the organization of this pipeline.")
	a.Describe(&r.Stage, "Stage of the upstream pipeline.")
	a.Describe(&r.Trigger, "Set true to start a run of this pipeline when the stage deploys a new release. If you omit it, the source is part of the release but never starts a run.")
}

func (r *Artifact) Annotate(a infer.Annotator) {
	a.Describe(r, `Publishes a value for the pipelines that read this stage with a PipelineSource. The artifact has the name of the resource. It succeeds when its stage admits the release and its value is known.

## Example Usage

`+"```"+`typescript
import * as delivery from "@pulumi/delivery";

new delivery.Artifact("clusterEndpoint", {
    stage: prod,
    value: cluster.endpoint,
});
`+"```")
}

func (r *ArtifactArgs) Annotate(a infer.Annotator) {
	a.Describe(r, "Artifact settings.")
	a.Describe(&r.Stage, "Stage that publishes the artifact.")
	a.Describe(&r.Value, "Value to publish. It can be any value, including a secret or a structure.")
}
