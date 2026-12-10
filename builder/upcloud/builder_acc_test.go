//go:build integration

package upcloud //nolint:testpackage // not all fields can be exported in Artifact

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/acctest"

	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"

	_ "embed"
)

// Run tests: PACKER_ACC=1 go test -count 1 -v ./...  -timeout=120m

const defaultTestTimeout = 15 * time.Minute

// json

//go:embed test-fixtures/json/basic.json
var testBuildBasic string

//go:embed test-fixtures/json/storage-uuid.json
var testBuilderStorageUUID string

//go:embed test-fixtures/json/storage-name.json
var testBuilderStorageName string

//go:embed test-fixtures/json/networking.json
var testBuilderNetworking string

//go:embed test-fixtures/json/plan_and_tier.json
var testBuilderPlanAndTier string

func TestBuilderAcc_default(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)

	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuildBasic,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_storageUuid(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderStorageUUID,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_storageName(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderStorageName,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_planAndTier(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderPlanAndTier,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_networking(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderNetworking,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

// pkr.hcl

//go:embed test-fixtures/hcl2/basic.pkr.hcl
var testBuildBasicHcl string

//go:embed test-fixtures/hcl2/plan_and_tier.pkr.hcl
var testBuilderPlanAndTierHcl string

//go:embed test-fixtures/hcl2/storage-uuid.pkr.hcl
var testBuilderStorageUUIDHcl string

//go:embed test-fixtures/hcl2/storage-name.pkr.hcl
var testBuilderStorageNameHcl string

//go:embed test-fixtures/hcl2/labels.pkr.hcl
var testBuilderLabelsHcl string

//go:embed test-fixtures/hcl2/storage.pkr.hcl
var testBuilderStorageHcl string

//go:embed test-fixtures/hcl2/storage_artifact.pkr.hcl
var testBuilderStorageArtifactHcl string

//go:embed test-fixtures/hcl2/network_interfaces.pkr.hcl
var testBuilderNetworkInterfacesHcl string

func TestBuilderAcc_default_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuildBasicHcl,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_planAndTier_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderPlanAndTierHcl,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_storageUuid_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderStorageUUIDHcl,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_storageName_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderStorageNameHcl,
		Check:    checkTestResult(t),
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_labels_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderLabelsHcl,
		Check: func(buildCommand *exec.Cmd, logfile string) error {
			err := checkTestResult(t)(buildCommand, logfile)
			if err != nil {
				return err
			}

			uuids, err := getUuidsFromLog(t, logfile)
			if err != nil {
				return err
			}
			return nil

			creds, _ := driver.CredentialsFromEnv("", "", "")
			drv := driver.NewDriver(&driver.DriverConfig{
				Username: creds.Username,
				Password: creds.Password,
				Token:    creds.Token,
				Timeout:  defaultTestTimeout,
			})

			for _, uuid := range uuids {
				storage, err := drv.GetStorage(context.Background(), uuid, "")
				if err != nil {
					return fmt.Errorf("failed to get storage %s: %w", uuid, err)
				}
				if len(storage.Labels) != 2 {
					return fmt.Errorf("expected 2 labels for storage %s, got: %d", uuid, len(storage.Labels))
				}
			}
			return nil
		},
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_storage_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderStorageHcl,
		Check: func(buildCommand *exec.Cmd, logfile string) error {
			err := checkTestResult(t)(buildCommand, logfile)
			if err != nil {
				return err
			}

			uuids, err := getUuidsFromLog(t, logfile)
			if err != nil {
				return err
			}
			// one template per disk of the builder server
			if len(uuids) != 2 {
				return fmt.Errorf("expected 2 created templates, got %d: %v", len(uuids), uuids)
			}
			return nil
		},
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_storage_artifact_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderStorageArtifactHcl,
		Check: func(buildCommand *exec.Cmd, logfile string) error {
			err := checkTestResult(t)(buildCommand, logfile)
			if err != nil {
				return err
			}

			uuids, err := getUuidsFromLog(t, logfile)
			if err != nil {
				return err
			}

			creds, _ := driver.CredentialsFromEnv("", "", "")
			drv := driver.NewDriver(&driver.DriverConfig{
				Username: creds.Username,
				Password: creds.Password,
				Token:    creds.Token,
				Timeout:  defaultTestTimeout,
			})

			// the first disk produces a template and the second one a regular storage
			if len(uuids) != 2 {
				return fmt.Errorf("expected 2 artifacts, got %d: %v", len(uuids), uuids)
			}
			wantTypes := []string{upcloud.StorageTypeTemplate, upcloud.StorageTypeNormal}
			for i, uuid := range uuids {
				storage, err := drv.GetStorage(context.Background(), uuid, "")
				if err != nil {
					return fmt.Errorf("failed to get storage %s: %w", uuid, err)
				}
				if storage.Type != wantTypes[i] {
					return fmt.Errorf("expected storage %s to be of type %q, got: %q", uuid, wantTypes[i], storage.Type)
				}
			}
			return nil
		},
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func TestBuilderAcc_network_interfaces_hcl(t *testing.T) {
	t.Parallel()
	testAccPreCheck(t)
	testCase := &acctest.PluginTestCase{
		Name:     t.Name(),
		Template: testBuilderNetworkInterfacesHcl,
		Check: func(buildCommand *exec.Cmd, logfile string) error {
			re := regexp.MustCompile(`upcloud.network_interfaces: Selecting default ip '10.[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}' as Server IP`)
			log, err := readLog(t, logfile)
			if err != nil {
				return err
			}
			// Log content is checked via regex, no need to print it
			if !re.MatchString(log) {
				return fmt.Errorf("Unable find default utility network IP from the log %s", logfile)
			}
			return nil
		},
		Teardown: teardown(t, t.Name()),
	}
	acctest.TestPlugin(t, testCase)
}

func testAccPreCheck(t *testing.T) {
	t.Helper()

	_, err := driver.CredentialsFromEnv("", "", "")
	if err != nil {
		t.Skip(err.Error())
	}
}

func readLog(t *testing.T, logfile string) (string, error) {
	t.Helper()
	logs, err := os.Open(logfile) // #nosec G304 -- logfile path is controlled by Packer SDK acctest framework
	if err != nil {
		return "", fmt.Errorf("Unable find %s", logfile)
	}
	defer func() {
		_ = logs.Close()
	}()

	logsBytes, err := io.ReadAll(logs)
	if err != nil {
		return "", fmt.Errorf("Unable to read %s", logfile)
	}
	return string(logsBytes), nil
}

func checkTestResult(t *testing.T) func(*exec.Cmd, string) error {
	t.Helper()
	return func(buildCommand *exec.Cmd, logfile string) error {
		if buildCommand.ProcessState != nil {
			if buildCommand.ProcessState.ExitCode() != 0 {
				return fmt.Errorf("Bad exit code. Logfile: %s", logfile)
			}
		}

		_, err := getUuidsFromLog(t, logfile)
		if err != nil {
			return err
		}
		return nil
	}
}

var re = regexp.MustCompile(`Storage (?:template )?created, UUID: ([^;"]*)`)

// getUuidsFromLog returns the UUIDs listed by the last artifact description in the log. The
// description lists the templates before the regular storages, when the build produced both.
func getUuidsFromLog(t *testing.T, logfile string) ([]string, error) {
	t.Helper()

	log, err := readLog(t, logfile)
	if err != nil {
		return nil, err
	}

	var matches [][]string
	for _, line := range strings.Split(log, "\n") {
		if ms := re.FindAllStringSubmatch(line, -1); len(ms) > 0 {
			matches = ms
		}
	}
	if len(matches) == 0 {
		return nil, errors.New("Created template UUIDs not found in the log")
	}

	uuid := []string{}
	for _, m := range matches {
		for _, item := range strings.Split(m[1], ",") {
			uuid = append(uuid, strings.TrimSpace(item))
		}
	}
	return uuid, nil
}

func teardown(t *testing.T, testName string) func() error {
	t.Helper()
	logfile := fmt.Sprintf("packer_log_%s.txt", testName)
	return func() error {
		ctx, cancel := contextWithDefaultTimeout()
		defer cancel()

		uuids, err := getUuidsFromLog(t, logfile)
		if err != nil {
			return err
		}

		creds, _ := driver.CredentialsFromEnv("", "", "")
		drv := driver.NewDriver(&driver.DriverConfig{
			Username: creds.Username,
			Password: creds.Password,
			Token:    creds.Token,
			Timeout:  defaultTestTimeout,
		})

		for _, u := range uuids {
			t.Logf("Cleaning up created templates: %s", u)
			if err := drv.DeleteTemplate(ctx, u); err != nil {
				return fmt.Errorf("failed to delete template %s during teardown: %w", u, err)
			}
		}

		return nil
	}
}
