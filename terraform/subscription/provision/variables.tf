variable "subscription_name" {
  type = string
  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{1,38}[a-z0-9]$", var.subscription_name))
    error_message = "subscription_name must be lowercase DNS-safe with 3-40 characters."
  }
}
variable "billing_scope" {
  type = string
  validation {
    condition     = can(regex("^/providers/Microsoft.Billing/billingAccounts/[0-9]+/enrollmentAccounts/[0-9]+$", var.billing_scope))
    error_message = "An approved EA enrollment-account scope is required."
  }
}
variable "management_group" {
  type = string
  validation {
    condition     = can(regex("^/providers/Microsoft.Management/managementGroups/[A-Za-z0-9_-]{1,90}$", var.management_group))
    error_message = "An approved management group scope is required."
  }
}
variable "owner" {
  type = string
  validation {
    condition     = length(trimspace(var.owner)) > 0
    error_message = "owner is required; this is metadata, not an Azure RBAC owner assignment."
  }
}
variable "approval_reference" {
  type = string
  validation {
    condition     = length(trimspace(var.approval_reference)) > 0
    error_message = "approval_reference is required."
  }
}
variable "live_enabled" {
  type    = string
  default = "false"
  validation {
    condition     = contains(["false", "true"], var.live_enabled)
    error_message = "live_enabled must be false or true."
  }
}
variable "azure_tenant_id" { type = string }
variable "azure_subscription_id" { type = string }
variable "azure_client_id" { type = string }
variable "azure_client_secret" {
  type      = string
  sensitive = true
}
variable "labels" { type = map(string) }
