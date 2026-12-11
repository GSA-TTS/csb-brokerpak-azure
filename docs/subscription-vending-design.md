---
title: 'Draft Azure subscription-vending broker contract'
description: 'Disabled-by-default subscription-vending design pending approved billing and delegation scopes'
status: 'draft'
tier: 2
last_updated: '2026-10-28'
nist_controls: ['AC-3', 'AC-6', 'AU-12', 'CM-5', 'CM-8', 'SI-10']
---

# Azure subscription vending

Tracking: https://github.com/GSA-TTS/cloud-sandbox/issues/87
Stacked base: `344ad511f0e531bb95bf82d9e264c443da8651cf` (unmerged feature revision).
This draft does not register a service, create a subscription or grant billing IAM.

## Boundary and authorization gates

Operator billing-account/management-group read access works; subscription vending
authority is not verified. Approved agreement/enrollment account, management group
and dedicated bootstrap/delegation workflow are unset. Runtime Contributor and the
combined AKS/resource role do not establish billing-scope subscription creation.

Choose actual subscription vending via an approved billing/alias API in an ADR.
Enterprise Agreement, MCA and other agreements have different supported APIs and
permissions. Do not copy an enrollment scope from visible accounts or assume every
agreement supports the same flow. A resource-group service is a distinct offering,
not a net-new subscription/account substitute.

## Proposed OSBAPI contract

- Offering `csb-azure-subscription`, plan `governed-sandbox`; stable IDs allocated
  after boundary approval. Provisioning dispatcher disabled by default.
- Inputs: validated request/alias name, owner, approval and authoritative lease
  reference. Billing/enrollment and management-group scopes are operator settings.
- Async create requires accepts_incomplete, durable request fingerprint, alias/
  provider-operation ID and returned subscription correlation. Never recreate an
  alias/account because the first request timed out.
- Baseline placement/policy/identity/budget bootstrap are separately evidenced
  stages. Partial failure stays failed/blocked; do not advertise compliance from
  subscription creation alone.
- Metadata and short-lived delegation recipe only after approved access design;
  no tenant/subscription administrator secret returned by bind.
- Unknown operation handles cannot return succeeded. Handles are instance-bound.
  Update must not replace a subscription or change billing scope implicitly.

## Deprovision safety

Subscription cancellation, disabled state, retention and eventual deletion are not
equivalent to Terraform resource-group destroy. Reconcile child resources and
billing responsibilities, revoke approved binding delegation, then follow explicit
operator-approved cancellation policy. Do not automate cancellation from a TTL tag
or remove state before evidence proves the agreed terminal disposition.

## Implementation increments and acceptance

1. Billing agreement/API and dedicated bootstrap/runtime ADR; verified permissions.
2. Catalog/schema and disabled dispatcher, stable IDs and compatibility tests.
3. Durable async adapter, retry correlation and orphan-operation recovery.
4. Placement/guardrail/budget/delegation contract with approval and OSCAL evidence.
5. Gated live create, denied/partial-failure cases and approved cancellation proof.

Test unsupported agreement, wrong tenant/scope, missing permissions, existing alias,
conflicting retries, delayed create/cancel, restart, unknown operations, partial
baseline failure and outstanding child resources. Raw provider success is not an
ATO, compliance or immediate zero-cost claim.

AI-assisted design: GPT 6.1 Sol/OpenCode. Human review required; live actions off.

## Executable contract probe

## HCL provisioning increment

`terraform/subscription/provision/` uses exact AzureRM 4.76.0 with
azurerm_subscription and management-group subscription association. The branch
manifest registers `azure-subscription.yml`. CSB owns OpenTofu execution and state;
the Go probe is not a subscription provisioning loop.

Creation is disabled unless operator config explicitly enables it. prevent_destroy
protects subscription/placement and provider prevent_cancellation_on_destroy=true
provides an additional cancellation guard. Ordinary CF delete cannot be claimed
as successful cancellation. No existing subscription adoption input is exposed.
Owner is a tag, not an RBAC owner assignment; the authorized creating principal's
actual ownership remains a separate review gate. No baseline or delegated-access
policy has been implemented. Empty bind returns provision metadata via CSB only.

Run `mise exec -- tofu test` in the module for mocked plan tests. They do not
verify EA creation rights or prove a live subscription. The offering is not deployed.
Local OpenTofu 1.13.2 and bundled 1.11.8 remain separate compatibility targets.

### Earlier probe

`go test -race ./tools/tenancycontract` tests a provider-free request/scope validator.
Valid input still returns `ErrLiveDisabled`. The package is not broker-dispatched,
has no provider adapter/store and cannot create a subscription. Only the EA
enrollment-account syntax is modeled; other agreements are explicitly rejected.
This is a provisional format choice, not selection of an actual billing agreement.
Permission and approval authenticity must be verified independently.
