package integration_test

import (
	testframework "github.com/cloudfoundry/cloud-service-broker/v2/brokerpaktestframework"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Subscription vending configuration", func() {
	BeforeEach(func() {
		Expect(mockTerraform.SetTFState([]testframework.TFStateValue{})).To(Succeed())
	})
	AfterEach(func() {
		Expect(mockTerraform.Reset()).To(Succeed())
	})
	It("passes operator-only billing scope and the disabled gate to HCL", func() {
		_, err := broker.Provision("csb-azure-subscription", "governed-sandbox", map[string]any{})
		Expect(err).NotTo(HaveOccurred())
		Expect(mockTerraform.FirstTerraformInvocationVars()).To(SatisfyAll(
			HaveKeyWithValue("subscription_name", "gsa-tts-sandbox"),
			HaveKeyWithValue("billing_scope", "/providers/Microsoft.Billing/billingAccounts/123/enrollmentAccounts/456"),
			HaveKeyWithValue("management_group", "/providers/Microsoft.Management/managementGroups/test"),
			HaveKeyWithValue("live_enabled", "false"),
		))
	})
})
