mock_provider "azurerm" {}

variables {
  subscription_name     = "sandbox-subscription"
  billing_scope         = "/providers/Microsoft.Billing/billingAccounts/123/enrollmentAccounts/456"
  management_group      = "/providers/Microsoft.Management/managementGroups/test"
  owner                 = "team:test"
  approval_reference    = "approval:test"
  azure_tenant_id       = "12345678-1234-1234-1234-123456789012"
  azure_subscription_id = "12345678-1234-1234-1234-123456789012"
  azure_client_id       = "12345678-1234-1234-1234-123456789012"
  azure_client_secret   = "test"
  labels                = {}
}

run "disabled_by_default" {
  command         = plan
  expect_failures = [azurerm_subscription.subscription]
}

run "enabled_subscription_plan" {
  command = plan
  variables { live_enabled = "true" }
  assert {
    condition     = azurerm_subscription.subscription.billing_scope_id == var.billing_scope
    error_message = "Billing scope must remain the explicitly configured scope."
  }
}
