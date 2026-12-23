package login

import (
	"aws-mfa/external/ini"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"testing"
)

func createCredentials(t *testing.T, contents string) *ini.AwsCredentials {
	t.Helper()

	path := filepath.Join(t.TempDir(), "credentials")
	err := os.WriteFile(path, []byte(contents), 0600)
	assert.NoError(t, err)

	credentials, err := ini.NewAwsCredentials(path)
	assert.NoError(t, err)

	return credentials
}

func Test_getLongTermProfileFromConfig_readsLongTermProfile(t *testing.T) {
	credentials := createCredentials(t, "[default]\nlong_term_profile = default-long-term\n")

	longTermProfile, err := getLongTermProfileFromConfig(credentials, "default")

	assert.NoError(t, err)
	assert.Equal(t, "default-long-term", longTermProfile)
}

func Test_getLongTermProfileFromConfig_ignoresSourceProfile(t *testing.T) {
	credentials := createCredentials(t, "[default]\nsource_profile = default-long-term\n")

	_, err := getLongTermProfileFromConfig(credentials, "default")

	assert.ErrorContains(t, err, "unable to read long_term_profile from profile default")
}

func Test_setSensibleDefaults_profileAndDurationUnspecified(t *testing.T) {
	outputProfile, outputDuration := setSensibleDefaults("", 0)

	assert.Equal(t, "default", outputProfile)
	assert.Equal(t, 43200, outputDuration)
}

func Test_setSensibleDefaults_profileAndDurationSpecified(t *testing.T) {
	inputProfile := "DogCow"
	inputDuration := 26

	outputProfile, outputDuration := setSensibleDefaults(inputProfile, inputDuration)

	assert.Equal(t, inputProfile, outputProfile)
	assert.Equal(t, inputDuration, outputDuration)
}

func Test_getMfaCodeUnlessSpecified_returnsSameCodeAsProvided(t *testing.T) {
	inputMfaCode := "266226"

	outputMfaCode, err := getMfaCodeUnlessSpecified(inputMfaCode)

	assert.NoError(t, err)
	assert.Equal(t, inputMfaCode, outputMfaCode)
}

func Test_getMfaCodeUnlessSpecified_returnsCodeFromStdin(t *testing.T) {
	stdinMfaCode := "266226"

	readPipe, writePipe, err := os.Pipe()
	assert.NoError(t, err)

	defer readPipe.Close()
	defer writePipe.Close()

	originalStdin := os.Stdin
	defer func() {
		// reset STDIN back to real STDIN
		os.Stdin = originalStdin
	}()
	os.Stdin = readPipe

	_, err = writePipe.WriteString(stdinMfaCode + "\n")
	assert.NoError(t, err)

	outputMfaCode, err := getMfaCodeUnlessSpecified("")

	assert.NoError(t, err)
	assert.Equal(t, stdinMfaCode, outputMfaCode)
}
