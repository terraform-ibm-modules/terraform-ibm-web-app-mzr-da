// Tests in this file are run in the PR pipeline and the continuous testing pipeline
package test

import (
	"fmt"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/ssh"
	"github.com/stretchr/testify/assert"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/cloudinfo"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/testschematic"
)

const defaultExampleTerraformDir = "solutions/e2e"

// Need to use different regions per test to ensure there is no clash in SSH keys as ssh key value has to be unique per VPC region
const region1 = "us-south"
const region2 = "us-east"

var (
	sharedInfoSvc *cloudinfo.CloudInfoService
	sshPublicKey  string
	sshPrivateKey string
)

func TestMain(m *testing.M) {
	var err error
	sharedInfoSvc, err = cloudinfo.NewCloudInfoServiceFromEnv("TF_VAR_ibmcloud_api_key", cloudinfo.CloudInfoServiceOptions{})
	if err != nil {
		log.Fatal(err)
	}

	// creating ssh keys
	tSsh := new(testing.T)
	rsaKeyPair, _ := ssh.GenerateRSAKeyPairE(tSsh, 4096)
	sshPublicKey = strings.TrimSuffix(rsaKeyPair.PublicKey, "\n") // removing trailing new lines
	sshPrivateKey = "<<EOF\n" + rsaKeyPair.PrivateKey + "EOF"
	if err := os.Setenv("TF_VAR_ssh_key", sshPublicKey); err != nil {
		tSsh.Fatalf("failed to set TF_VAR_ssh_key: %v", err) // pragma: allowlist secret
	}
	if err := os.Setenv("TF_VAR_ssh_private_key", sshPrivateKey); err != nil {
		tSsh.Fatalf("failed to set TF_VAR_ssh_private_key: %v", err) // pragma: allowlist secret
	}

	// use trial instance for tests
	if err := os.Setenv("TF_VAR_sm_service_plan", "trial"); err != nil {
		tSsh.Fatalf("failed to set TF_VAR_sm_service_plan: %v", err)
	}
	os.Exit(m.Run())
}

func setupOptions(t *testing.T, prefix string, dir string, region string) *testschematic.TestSchematicOptions {
	options := testschematic.TestSchematicOptionsDefault(&testschematic.TestSchematicOptions{
		Testing: t,
		Prefix:  prefix,
		TarIncludePatterns: []string{
			"*.tf",
			fmt.Sprintf("%s/*.tf", dir),
			fmt.Sprintf("%s/*.tftpl", dir),
			fmt.Sprintf("%s/templates/*", dir),
			fmt.Sprintf("%s/postgresql/*/*", dir),
		},
		TemplateFolder:         dir,
		Tags:                   []string{"test-schematic"},
		Region:                 region,
		DeleteWorkspaceOnFail:  false,
		WaitJobCompleteMinutes: 120,
		TerraformVersion:       "terraform_v1.12.2",
		CloudInfoService:       sharedInfoSvc,
	})

	options.TerraformVars = []testschematic.TestSchematicTerraformVar{
		{Name: "ibmcloud_api_key", Value: options.RequiredEnvironmentVars["TF_VAR_ibmcloud_api_key"], DataType: "string", Secure: true},
		{Name: "region", Value: options.Region, DataType: "string"},
		{Name: "prefix", Value: options.Prefix, DataType: "string"},
		{Name: "ssh_key", Value: sshPublicKey, DataType: "string"},
		{Name: "ssh_private_key", Value: sshPrivateKey, DataType: "string", Secure: true},
		{Name: "sm_service_plan", Value: "trial", DataType: "string"},
	}

	return options
}

func TestRunDefaultExample(t *testing.T) {
	t.Parallel()

	options := setupOptions(t, "webapp", defaultExampleTerraformDir, region1)

	err := options.RunSchematicTest()
	assert.Nil(t, err, "This should not have errored")
}

func TestRunUpgradeExample(t *testing.T) {
	t.Parallel()

	options := setupOptions(t, "webapp-u", defaultExampleTerraformDir, region2)

	err := options.RunSchematicUpgradeTest()
	if !options.UpgradeTestSkipped {
		assert.Nil(t, err, "This should not have errored")
	}
}
