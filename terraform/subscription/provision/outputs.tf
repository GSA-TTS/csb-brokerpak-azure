output "subscription_id" { value = azurerm_subscription.subscription.subscription_id }
output "alias_id" { value = azurerm_subscription.subscription.id }
output "management_group" { value = var.management_group }
output "lifecycle_policy" { value = "operator-managed-retention; automatic cancellation and placement removal disabled" }
