provider "azurerm" {
  features {
    subscription {
      prevent_cancellation_on_destroy = true
    }
  }
  subscription_id                 = var.azure_subscription_id
  tenant_id                       = var.azure_tenant_id
  client_id                       = var.azure_client_id
  client_secret                   = var.azure_client_secret
  resource_provider_registrations = "none"
}
