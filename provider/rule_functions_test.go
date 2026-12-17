// Copyright 2026, Pulumi Corporation. All rights reserved.

package main

import (
	"context"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/property"
)

func TestApprovalDefaultsCountToOne(t *testing.T) {
	resp, err := Approval{}.Invoke(context.Background(), infer.FunctionRequest[ApprovalArgs]{
		Input: ApprovalArgs{Approvers: []string{"alice"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Output.Kind != "approval" || resp.Output.Count != 1 {
		t.Fatalf("rule = %#v", resp.Output)
	}
}

func TestApprovalRejectsNegativeCount(t *testing.T) {
	_, err := Approval{}.Invoke(context.Background(), infer.FunctionRequest[ApprovalArgs]{
		Input: ApprovalArgs{Count: -1},
	})
	if err == nil {
		t.Fatal("expected an error for a negative count")
	}
}

func TestHTTPRequiresURLAndSuccessExpression(t *testing.T) {
	_, err := HTTP{}.Invoke(context.Background(), infer.FunctionRequest[HTTPArgs]{
		Input: HTTPArgs{URL: "https://example.com"},
	})
	if err == nil {
		t.Fatal("expected an error for a missing successExpression")
	}
	resp, err := HTTP{}.Invoke(context.Background(), infer.FunctionRequest[HTTPArgs]{
		Input: HTTPArgs{URL: "https://example.com", SuccessExpression: "status == 200 && body.status == \"ok\""},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Output.Kind != "http" || resp.Output.URL != "https://example.com" {
		t.Fatalf("rule = %#v", resp.Output)
	}
}

func TestManualIsAlwaysValid(t *testing.T) {
	resp, err := Manual{}.Invoke(context.Background(), infer.FunctionRequest[ManualArgs]{Input: ManualArgs{Name: "dashboards", Description: "check the dashboards"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Output.Kind != "manual" || resp.Output.Name != "dashboards" || resp.Output.Description != "check the dashboards" {
		t.Fatalf("rule = %#v", resp.Output)
	}
}

// A manual gate reaches the service as the rule in the when of its stage.
func TestManualRuleOnTheWire(t *testing.T) {
	service := newFakeService(t)
	server := newServer(t)

	for _, args := range []map[string]property.Value{{"name": property.New("dashboards"), "description": property.New("check the dashboards")}, {}} {
		invoked, err := server.Invoke(p.InvokeRequest{Token: "delivery:index:manual", Args: property.NewMap(args)})
		require.NoError(t, err)
		require.Empty(t, invoked.Failures)

		request := stageRequest(property.New(invoked.Return))
		request.DryRun = false
		_, err = server.Construct(request)
		require.NoError(t, err)
	}

	declarations := service.declared()
	require.Len(t, declarations, 2)
	assert.Equal(t, map[string]any{"kind": "manual", "name": "dashboards", "description": "check the dashboards"},
		declarations[0]["inputs"].(map[string]any)["when"])
	assert.Equal(t, map[string]any{"kind": "manual"}, declarations[1]["inputs"].(map[string]any)["when"])
}

func TestDecisionRuleOnTheWire(t *testing.T) {
	service := newFakeService(t)
	server := newServer(t)

	invoked, err := server.Invoke(p.InvokeRequest{Token: "delivery:index:decision", Args: property.NewMap(map[string]property.Value{
		"questions": property.New(map[string]property.Value{"unsafe": property.New(map[string]property.Value{
			"instructions": property.New("Does preview.value describe an unsafe change?"),
			"maximumRisk":  property.New(0.05),
		})}),
		"context": property.New(map[string]property.Value{"changeTicket": property.New("CHG-123")}),
	})})
	require.NoError(t, err)
	require.Empty(t, invoked.Failures)

	request := stageRequest(property.New(invoked.Return))
	request.DryRun = false
	_, err = server.Construct(request)
	require.NoError(t, err)

	declarations := service.declared()
	require.Len(t, declarations, 1)
	assert.Equal(t, map[string]any{
		"kind": "decision",
		"questions": map[string]any{"unsafe": map[string]any{
			"instructions": "Does preview.value describe an unsafe change?",
			"maximumRisk":  0.05,
		}},
		"context": map[string]any{"changeTicket": "CHG-123"},
	}, declarations[0]["inputs"].(map[string]any)["when"])
}

func TestDecisionValidation(t *testing.T) {
	validQuestion := DecisionQuestion{Instructions: "Is this safe?", MaximumRisk: 0.5}
	for _, tt := range []struct {
		name      string
		questions map[string]DecisionQuestion
		wantErr   string
	}{
		{name: "empty questions", wantErr: "decision needs at least one question"},
		{name: "empty question name", questions: map[string]DecisionQuestion{"": validQuestion}, wantErr: "name must not be empty"},
		{name: "empty instructions", questions: map[string]DecisionQuestion{"risk": {MaximumRisk: 0.5}}, wantErr: `question "risk" needs instructions`},
		{name: "risk below zero", questions: map[string]DecisionQuestion{"risk": {Instructions: "Is this safe?", MaximumRisk: -0.01}}, wantErr: `question "risk" maximumRisk must be between 0 and 1`},
		{name: "risk above one", questions: map[string]DecisionQuestion{"risk": {Instructions: "Is this safe?", MaximumRisk: 1.01}}, wantErr: `question "risk" maximumRisk must be between 0 and 1`},
		{name: "risk is nan", questions: map[string]DecisionQuestion{"risk": {Instructions: "Is this safe?", MaximumRisk: math.NaN()}}, wantErr: `question "risk" maximumRisk must be between 0 and 1`},
		{name: "risk boundaries", questions: map[string]DecisionQuestion{
			"always deny":  {Instructions: "Is this safe?", MaximumRisk: 0},
			"always allow": {Instructions: "Is this safe?", MaximumRisk: 1},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDecision(Rule{Kind: "decision", Questions: tt.questions})
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestLiteralDecisionRuleValidation(t *testing.T) {
	decisionValue := func(questions property.Value) property.Value {
		return property.New(property.NewMap(map[string]property.Value{
			"kind":      property.New("decision"),
			"questions": questions,
		}))
	}
	decision := func(questions map[string]property.Value) property.Value {
		return decisionValue(property.New(property.NewMap(questions)))
	}
	question := func(instructions string, maximumRisk float64) property.Value {
		return property.New(property.NewMap(map[string]property.Value{
			"instructions": property.New(instructions),
			"maximumRisk":  property.New(maximumRisk),
		}))
	}
	nested := func(kind string, child property.Value) property.Value {
		return property.New(property.NewMap(map[string]property.Value{
			"kind":  property.New(kind),
			"rules": property.New([]property.Value{child}),
		}))
	}

	for _, tt := range []struct {
		name    string
		when    property.Value
		wantErr string
	}{
		{name: "empty questions", when: decision(nil), wantErr: "decision needs at least one question"},
		{name: "empty question name", when: decision(map[string]property.Value{"": question("Is this safe?", 0.5)}), wantErr: "question name must not be empty"},
		{name: "question is not an object", when: decision(map[string]property.Value{"risk": property.New("not an object")}), wantErr: `question "risk" must be an object`},
		{name: "empty instructions", when: decision(map[string]property.Value{"risk": question("", 0.5)}), wantErr: `question "risk" needs instructions`},
		{name: "missing maximum risk", when: decision(map[string]property.Value{"risk": property.New(property.NewMap(map[string]property.Value{"instructions": property.New("Is this safe?")}))}), wantErr: `question "risk" maximumRisk must be between 0 and 1`},
		{name: "risk above one", when: decision(map[string]property.Value{"risk": question("Is this safe?", 5)}), wantErr: `question "risk" maximumRisk must be between 0 and 1`},
		{name: "nested all", when: nested("all", decision(map[string]property.Value{"risk": question("Is this safe?", -0.1)})), wantErr: `question "risk" maximumRisk must be between 0 and 1`},
		{name: "nested any", when: nested("any", decision(map[string]property.Value{"risk": question("Is this safe?", math.NaN())})), wantErr: `question "risk" maximumRisk must be between 0 and 1`},
		{name: "unknown questions", when: decisionValue(property.New(property.Computed))},
		{name: "unknown question", when: decision(map[string]property.Value{"risk": property.New(property.Computed)})},
		{name: "unknown instructions", when: decision(map[string]property.Value{"risk": property.New(property.NewMap(map[string]property.Value{
			"instructions": property.New(property.Computed),
			"maximumRisk":  property.New(0.5),
		}))})},
		{name: "unknown maximum risk", when: decision(map[string]property.Value{"risk": property.New(property.NewMap(map[string]property.Value{
			"instructions": property.New("Is this safe?"),
			"maximumRisk":  property.New(property.Computed),
		}))})},
		{name: "unknown question does not hide invalid question", when: decision(map[string]property.Value{
			"unknown": property.New(property.Computed),
			"invalid": question("Is this safe?", 5),
		}), wantErr: `question "invalid" maximumRisk must be between 0 and 1`},
		{name: "boundary values", when: decision(map[string]property.Value{
			"always deny":  question("Is this safe?", 0),
			"always allow": question("Is this safe?", 1),
		})},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := newServer(t)
			_, err := server.Construct(stageRequest(tt.when))
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestAllOfAndAnyOfRequireAtLeastOneRule(t *testing.T) {
	if _, err := (AllOf{}).Invoke(context.Background(), infer.FunctionRequest[CombinedRuleArgs]{}); err == nil {
		t.Fatal("expected an error for an empty rules list")
	}
	if _, err := (AnyOf{}).Invoke(context.Background(), infer.FunctionRequest[CombinedRuleArgs]{}); err == nil {
		t.Fatal("expected an error for an empty rules list")
	}

	children := []Rule{{Kind: "approval", Count: 1}, {Kind: "manual"}}
	resp, err := (AllOf{}).Invoke(context.Background(), infer.FunctionRequest[CombinedRuleArgs]{Input: CombinedRuleArgs{Rules: children}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Output.Kind != "all" || len(resp.Output.Rules) != 2 {
		t.Fatalf("rule = %#v", resp.Output)
	}

	resp, err = (AnyOf{}).Invoke(context.Background(), infer.FunctionRequest[CombinedRuleArgs]{Input: CombinedRuleArgs{Rules: children}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Output.Kind != "any" {
		t.Fatalf("rule = %#v", resp.Output)
	}
}

func TestTheValidatorsSupportExactlyTheRuleKinds(t *testing.T) {
	for _, kind := range append(slices.Clone(ruleKinds), "unknown") {
		errs := []error{
			validateRule(Rule{Kind: kind}, 1),
			validateRuleValue(property.New(map[string]property.Value{"kind": property.New(kind)}), 1, false),
		}
		for _, err := range errs {
			unsupported := err != nil && strings.Contains(err.Error(), "unsupported rule kind")
			assert.Equal(t, kind == "unknown", unsupported, "%s: %v", kind, err)
		}
	}
}

func ptr[T any](v T) *T { return &v }

func invokeHTTP(args HTTPArgs) (Rule, error) {
	args.URL, args.SuccessExpression = "https://example.com", "status == 200 && body.status == \"ok\""
	resp, err := HTTP{}.Invoke(context.Background(), infer.FunctionRequest[HTTPArgs]{Input: args})
	return resp.Output, err
}

func TestHTTPDefaults(t *testing.T) {
	rule, err := invokeHTTP(HTTPArgs{})
	require.NoError(t, err)
	assert.Equal(t, HTTPMethod("GET"), *rule.Method)
	assert.Equal(t, "30s", rule.Interval)
	assert.Equal(t, "10s", rule.RequestTimeout)
	assert.Equal(t, "24h", rule.Timeout)

	rule, err = invokeHTTP(HTTPArgs{Method: ptr(HTTPMethod("POST")), Interval: "5m", RequestTimeout: "3s", Timeout: "2h"})
	require.NoError(t, err)
	assert.Equal(t, HTTPMethod("POST"), *rule.Method)
	assert.Equal(t, "5m", rule.Interval)
	assert.Equal(t, "3s", rule.RequestTimeout)
	assert.Equal(t, "2h", rule.Timeout)
}

func TestHTTPLimits(t *testing.T) {
	for _, tc := range []struct {
		name, interval, requestTimeout, timeout, method, wantErr string
	}{
		{name: "interval 9s", interval: "9s", wantErr: "at least 10 seconds"},
		{name: "interval 10s", interval: "10s"},
		{name: "interval 1h", interval: "1h"},
		{name: "interval 61m", interval: "61m", wantErr: "at most 1 hour"},
		{name: "interval 90.5s", interval: "90.5s", wantErr: "whole-second"},
		{name: "requestTimeout 0", requestTimeout: "0s", wantErr: "positive whole-second"},
		{name: "requestTimeout 1s", requestTimeout: "1s"},
		{name: "requestTimeout 20s", requestTimeout: "20s"},
		{name: "requestTimeout 21s", requestTimeout: "21s", wantErr: "at most 20 seconds"},
		{name: "requestTimeout above interval", interval: "10s", requestTimeout: "11s", wantErr: "at most the interval"},
		{name: "requestTimeout equals interval", interval: "10s", requestTimeout: "10s"},
		{name: "timeout 59s", timeout: "59s", wantErr: "at least 1 minute"},
		{name: "timeout 1m", timeout: "1m"},
		{name: "timeout 168h", timeout: "168h"},
		{name: "timeout 169h", timeout: "169h", wantErr: "at most 168 hours"},
		{name: "timeout below interval", interval: "10m", timeout: "5m", wantErr: "at least the interval"},
		{name: "timeout equals interval", interval: "10m", timeout: "10m"},
		{name: "method PATCH", method: "PATCH"},
		{name: "method HEAD", method: "HEAD"},
		{name: "method DELETE", method: "DELETE", wantErr: "rule.method must be one of"},
		{name: "method lowercase", method: "get", wantErr: "rule.method must be one of"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var method *HTTPMethod
			if tc.method != "" {
				method = ptr(HTTPMethod(tc.method))
			}
			rule := Rule{Kind: "http", URL: "https://example.com", SuccessExpression: "status == 200",
				Interval: tc.interval, RequestTimeout: tc.requestTimeout, Timeout: tc.timeout, Method: method}
			fields := map[string]property.Value{
				"kind":              property.New("http"),
				"url":               property.New("https://example.com"),
				"successExpression": property.New("status == 200"),
			}
			for k, v := range map[string]string{"interval": tc.interval, "requestTimeout": tc.requestTimeout, "timeout": tc.timeout, "method": tc.method} {
				if v != "" {
					fields[k] = property.New(v)
				}
			}
			raw := property.New(property.NewMap(fields))
			for name, err := range map[string]error{"validateRule": validateRule(rule, 1), "validateRuleValue": validateRuleValue(raw, 1, false)} {
				if tc.wantErr == "" {
					assert.NoError(t, err, name)
				} else {
					assert.ErrorContains(t, err, tc.wantErr, name)
				}
			}
			_, err := invokeHTTP(HTTPArgs{Method: method, Interval: tc.interval, RequestTimeout: tc.requestTimeout, Timeout: tc.timeout})
			if tc.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tc.wantErr)
			}
		})
	}
}

func TestRawHTTPRuleRejectsEmptyDurations(t *testing.T) {
	httpRule := func(extra map[string]property.Value) property.Value {
		fields := map[string]property.Value{
			"kind":              property.New("http"),
			"url":               property.New("https://example.com"),
			"successExpression": property.New("status == 200"),
		}
		for k, v := range extra {
			fields[k] = v
		}
		return property.New(property.NewMap(fields))
	}
	for _, name := range []string{"interval", "requestTimeout", "timeout"} {
		empty := map[string]property.Value{name: property.New("")}
		assert.ErrorContains(t, validateRuleValue(httpRule(empty), 1, false), "rule."+name+" must be a positive whole-second")
		nested := property.New(property.NewMap(map[string]property.Value{
			"kind":  property.New("all"),
			"rules": property.New(property.NewArray([]property.Value{httpRule(empty)})),
		}))
		assert.ErrorContains(t, validateRuleValue(nested, 1, false), "rule."+name+" must be a positive whole-second")
		assert.NoError(t, validateRuleValue(httpRule(map[string]property.Value{name: property.New(property.Null)}), 1, false))
	}
	assert.NoError(t, validateRuleValue(httpRule(nil), 1, false))
}

func TestHTTPMethodSkipsUnknown(t *testing.T) {
	raw := property.New(property.NewMap(map[string]property.Value{
		"kind":              property.New("http"),
		"url":               property.New("https://example.com"),
		"successExpression": property.New("status == 200"),
		"method":            property.New(property.Computed),
	}))
	assert.NoError(t, validateRuleValue(raw, 1, false))
}

func TestScheduleValidatesCron(t *testing.T) {
	const notStandard = "rule.cron must be a standard cron expression in UTC"
	const tooOften = "rule.cron must not fire more often than every 5 minutes"
	invoke := func(cron string) (Rule, error) {
		resp, err := Schedule{}.Invoke(context.Background(), infer.FunctionRequest[ScheduleArgs]{Input: ScheduleArgs{Cron: cron}})
		return resp.Output, err
	}
	for _, cron := range []string{
		"0 15 * * 1-5", "0 20 * * 1-4", "*/15 9-17 * * *", "*/5 * * * *", "@daily", "@hourly", "@every 5m", "@every 1h",
		"0 0 1 1 *", "TZ=Europe/Berlin 0 9 * * *", "CRON_TZ=UTC 0 15 * * 1", "0,30 * * * *", "58,1 3 * * *", "58,1 3,5 * * *",
	} {
		out, err := invoke(cron)
		require.NoError(t, err, cron)
		assert.Equal(t, Rule{Kind: "schedule", Cron: cron}, out)
	}
	for message, crons := range map[string][]string{
		"rule.cron is required": {""},
		notStandard: {
			"61 * * * *", "* * * *", "0 15 * *", "0 0 15 * * 1", "0 0 0 15 * * 1-5", "@sometimes", "TZ=UTC", "CRON_TZ=UTC",
			"TZ=UTC 0 15 * *", "hello",
		},
		tooOften:                {"* * * * *", "*/2 * * * *", "0,3 * * * *", "58,1 * * * *", "58,1 23,0 * * *", "TZ=Europe/Berlin 58,1 3 * * *", "@every 1m", "@every 299s", "* * * 2 *"},
		"rule.cron never fires": {"0 0 30 2 *"},
	} {
		for _, cron := range crons {
			_, err := invoke(cron)
			assert.ErrorContains(t, err, message, cron)
			if err != nil && cron != "" {
				assert.NotContains(t, err.Error(), cron)
			}
		}
	}
}

func TestValidateCronNeverPanics(t *testing.T) {
	for _, cron := range []string{"TZ=", "TZ= ", "CRON_TZ=", "CRON_TZ= ", " ", "@", "@every", "@every x", "TZ=Nowhere/Land * * * * *", "\x00", "* * * * * *"} {
		require.NotPanics(t, func() { _ = validateCron(cron) }, cron)
	}
}

func TestScheduleRuleValue(t *testing.T) {
	rule := func(cron property.Value) property.Value {
		return property.New(property.NewMap(map[string]property.Value{
			"kind": property.New("schedule"),
			"cron": cron,
		}))
	}
	require.NoError(t, validateRuleValue(rule(property.New("0 15 * * 1-5")), 1, false))
	require.NoError(t, validateRuleValue(rule(property.New(property.Computed)), 1, false))
	require.NoError(t, validateRuleValue(rule(property.New("@daily")), 1, false))
	assert.Error(t, validateRuleValue(rule(property.New("0 15 * *")), 1, false))
	assert.Error(t, validateRuleValue(rule(property.New("0 15 * * 1-5").WithSecret(true)), 1, false))
}

func TestScheduleRuleInsideSecretRule(t *testing.T) {
	schedule := property.New(map[string]property.Value{
		"kind": property.New("schedule"),
		"cron": property.New("0 15 * * 1-5"),
	})
	http := property.New(map[string]property.Value{
		"kind":              property.New("http"),
		"url":               property.New("https://example.com/health"),
		"successExpression": property.New("status == 200"),
		"headers": property.New(map[string]property.Value{
			"Authorization": property.New("token").WithSecret(true),
		}),
	})
	all := func(rules property.Value) property.Value {
		return property.New(map[string]property.Value{"kind": property.New("all"), "rules": rules})
	}
	rules := property.New([]property.Value{schedule, http})
	for _, tc := range []struct {
		name    string
		rule    property.Value
		wantErr bool
	}{
		{name: "secret schedule", rule: schedule.WithSecret(true), wantErr: true},
		{name: "secret all rule", rule: all(rules).WithSecret(true), wantErr: true},
		{name: "secret rules array", rule: all(rules.WithSecret(true)), wantErr: true},
		{name: "plain all rule with a secret header", rule: all(rules)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateRuleValue(tc.rule, 1, false)
			if tc.wantErr {
				assert.ErrorContains(t, err, "rule.cron must not be a secret")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
