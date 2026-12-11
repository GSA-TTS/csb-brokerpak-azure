package tenancycontract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudfoundry/cloud-service-broker/v2/pkg/providers/tf"
	"github.com/cloudfoundry/cloud-service-broker/v2/pkg/varcontext/interpolation"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Validate this definition against CSB itself, not a duplicate schema.
func TestBrokerTenancyDefinitions(t *testing.T) {
	paths := []string{
		"../../azure-subscription.yml",
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var definition tf.TfServiceDefinitionV1
			if err := yaml.Unmarshal(data, &definition); err != nil {
				t.Fatal(err)
			}
			if err := definition.ProvisionSettings.LoadTemplate(filepath.Dir(path)); err != nil {
				t.Fatal(err)
			}
			if err := definition.Validate(); err != nil {
				t.Fatal(err)
			}
			for _, input := range definition.ProvisionSettings.Computed {
				expression, ok := input.Default.(string)
				if !ok {
					t.Fatalf("computed input %s must be a string expression", input.Name)
				}
				if strings.HasPrefix(expression, "${config(\"") {
					key := strings.TrimSuffix(strings.TrimPrefix(expression, "${config(\""), "\")}")
					viper.Set(key, "test-value")
				}
				_, err := interpolation.Eval(expression, map[string]any{"request.default_labels": map[string]string{}})
				if err != nil {
					t.Fatalf("computed input %s: %v", input.Name, err)
				}
			}
		})
	}
}
