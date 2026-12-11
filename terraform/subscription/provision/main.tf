resource "azurerm_subscription" "subscription" {
  alias             = var.subscription_name
  subscription_name = var.subscription_name
  billing_scope_id  = var.billing_scope
  tags = merge(var.labels, {
    ManagedBy         = "cloud-service-broker"
    Environment       = "sandbox"
    Owner             = var.owner
    ApprovalReference = var.approval_reference
  })

  lifecycle {
    prevent_destroy = true
    precondition {
      condition     = var.live_enabled == "true"
      error_message = "Subscription vending is disabled until an operator approves and enables this offering."
    }
  }
}

resource "azurerm_management_group_subscription_association" "placement" {
  management_group_id = var.management_group
  subscription_id     = "/subscriptions/${azurerm_subscription.subscription.subscription_id}"
  lifecycle {
    prevent_destroy = true
  }
}
