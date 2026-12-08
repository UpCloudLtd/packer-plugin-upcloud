//go:build !integration

package upcloud_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/UpCloudLtd/packer-plugin-upcloud/builder/upcloud"
	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
)

func TestConfig_Prepare_ValidUsernamePassword(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)
	assert.Equal(t, "testuser", c.Username)
	assert.Equal(t, "testpass", c.Password)
	assert.Empty(t, c.Token)
}

func TestConfig_Prepare_ValidAPIToken(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"token":        "test-api-token",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)
	assert.Equal(t, "test-api-token", c.Token)
	assert.Empty(t, c.Username)
	assert.Empty(t, c.Password)
}

func TestConfig_Prepare_BothAuthMethods(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"token":        "test-api-token",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Equal(t, "test-api-token", c.Token)
	assert.Empty(t, c.Username)
	assert.Empty(t, c.Password)
	assert.Empty(t, warns)
}

func TestConfig_Prepare_NoAuthMethods(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "credentials not found")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_OnlyUsername(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "credentials not found")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_OnlyPassword(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "credentials not found")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_MissingZone(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'zone' must be specified")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_MissingStorage(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
			"zone":     "fi-hel1",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one 'storage' block must be specified")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_TemplatePrefix(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":        "testuser",
			"password":        "testpass",
			"zone":            "fi-hel1",
			"storage_uuid":    "01000000-0000-4000-8000-000030060200",
			"template_prefix": "custom-prefix",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)
	assert.Equal(t, "custom-prefix", c.TemplatePrefix)
	assert.Empty(t, c.TemplateName)
}

func TestConfig_Prepare_TemplateName(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":      "testuser",
			"password":      "testpass",
			"zone":          "fi-hel1",
			"storage_uuid":  "01000000-0000-4000-8000-000030060200",
			"template_name": "my-custom-template",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)
	assert.Equal(t, "my-custom-template", c.TemplateName)
	assert.Empty(t, c.TemplatePrefix)
}

func TestConfig_Prepare_BothTemplateFields(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":        "testuser",
			"password":        "testpass",
			"zone":            "fi-hel1",
			"storage_uuid":    "01000000-0000-4000-8000-000030060200",
			"template_prefix": "custom-prefix",
			"template_name":   "my-custom-template",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "you can either use 'template_prefix' or 'template_name' in your configuration")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_LongTemplatePrefix(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	longPrefix := "this-is-a-very-long-template-prefix-that-exceeds-the-limit"
	raws := []interface{}{
		map[string]interface{}{
			"username":        "testuser",
			"password":        "testpass",
			"zone":            "fi-hel1",
			"storage_uuid":    "01000000-0000-4000-8000-000030060200",
			"template_prefix": longPrefix,
		},
	}

	warns, err := c.Prepare(raws...)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'template_prefix' must be 0-40 characters")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_LongTemplateName(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	longName := "this-is-a-very-long-template-name-that-exceeds-the-limit"
	raws := []interface{}{
		map[string]interface{}{
			"username":      "testuser",
			"password":      "testpass",
			"zone":          "fi-hel1",
			"storage_uuid":  "01000000-0000-4000-8000-000030060200",
			"template_name": longName,
		},
	}

	warns, err := c.Prepare(raws...)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'template_name' is limited to 40 characters")
	assert.Empty(t, warns)
}

func TestConfig_Prepare_Defaults(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)

	// Check defaults
	assert.Equal(t, "custom-image", c.TemplatePrefix)
	assert.Equal(t, 25, c.StorageSize)
	assert.Equal(t, "maxiops", c.StorageTier)
	assert.Equal(t, upcloud.DefaultTimeout, c.Timeout)
	assert.Equal(t, "ssh", c.Comm.Type)
	assert.Equal(t, "root", c.Comm.SSHUsername)
}

func TestConfig_setEnv_APIToken(t *testing.T) {
	t.Setenv(driver.EnvConfigAPIToken, "test-token")

	c := &upcloud.Config{}
	err := c.SetEnv()
	assert.NoError(t, err)
	assert.Equal(t, "test-token", c.Token)
}

func TestConfig_setEnv_DoesNotOverrideExisting_basic(t *testing.T) {
	t.Setenv(driver.EnvConfigUsername, "env-user")
	t.Setenv(driver.EnvConfigPassword, "env-pass")
	t.Setenv(driver.EnvConfigAPIToken, "env-token")

	c := &upcloud.Config{
		Username: "existing-user",
		Password: "existing-pass",
	}
	err := c.SetEnv()
	assert.NoError(t, err)

	// Should not override existing values
	assert.Equal(t, "existing-user", c.Username)
	assert.Equal(t, "existing-pass", c.Password)
	assert.Empty(t, c.Token)
}

func TestConfig_setEnv_DoesNotOverrideExisting_token(t *testing.T) {
	t.Setenv(driver.EnvConfigUsername, "env-user")
	t.Setenv(driver.EnvConfigPassword, "env-pass")
	t.Setenv(driver.EnvConfigAPIToken, "env-token")

	c := &upcloud.Config{
		Username: "existing-user",
		Password: "existing-pass",
		Token:    "existing-token",
	}
	err := c.SetEnv()
	assert.NoError(t, err)

	// Should not override existing values
	assert.Empty(t, c.Username)
	assert.Empty(t, c.Password)
	assert.Equal(t, "existing-token", c.Token)
}

func TestConfig_DefaultIPaddress(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{
		NetworkInterfaces: []upcloud.NetworkInterface{
			{
				Type: upcloud.InterfaceTypePublic,
				IPAddresses: []upcloud.IPAddress{
					{
						Family:  "IPv4",
						Default: false,
					},
					{
						Family:  "IPv4",
						Default: true,
					},
				},
			},
			{
				Type: upcloud.InterfaceTypePrivate,
				IPAddresses: []upcloud.IPAddress{
					{
						Family:  "IPv4",
						Default: false,
					},
				},
			},
		},
	}

	ip, ifaceType := c.DefaultIPaddress()
	assert.NotNil(t, ip)
	assert.Equal(t, "IPv4", ip.Family)
	assert.True(t, ip.Default)
	assert.Equal(t, upcloud.InterfaceTypePublic, ifaceType)
}

func TestConfig_StorageName(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_name": "Ubuntu Server 24.04",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)
	assert.Equal(t, "Ubuntu Server 24.04", c.StorageName)
	assert.Empty(t, c.StorageUUID)
}

func TestConfig_Prepare_CustomValues(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"token":                  "test-token",
			"zone":                   "de-fra1",
			"storage_uuid":           "01000000-0000-4000-8000-000030060200",
			"template_name":          "my-custom-template",
			"storage_size":           50,
			"storage_tier":           "standard",
			"state_timeout_duration": "10m",
			"boot_wait":              "30s",
			"clone_zones":            []string{"nl-ams1", "us-nyc1"},
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)

	assert.Equal(t, "test-token", c.Token)
	assert.Equal(t, "de-fra1", c.Zone)
	assert.Equal(t, "my-custom-template", c.TemplateName)
	assert.Equal(t, 50, c.StorageSize)
	assert.Equal(t, "standard", c.StorageTier)
	assert.Equal(t, 10*time.Minute, c.Timeout)
	assert.Equal(t, 30*time.Second, c.BootWait)
	assert.Equal(t, []string{"nl-ams1", "us-nyc1"}, c.CloneZones)
}

func TestConfig_validateNetworkInterfaces(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		interfaces     []upcloud.NetworkInterface
		expectError    bool
		errorSubstring string
	}{
		{
			name: "valid public interface",
			interfaces: []upcloud.NetworkInterface{
				{
					Type: upcloud.InterfaceTypePublic,
					IPAddresses: []upcloud.IPAddress{
						{Family: "IPv4", Default: true},
					},
				},
			},
			expectError: false,
		},
		{
			name: "valid private interface with UUID",
			interfaces: []upcloud.NetworkInterface{
				{
					Type:    upcloud.InterfaceTypePrivate,
					Network: "01234567-89ab-cdef-0123-456789abcdef",
					IPAddresses: []upcloud.IPAddress{
						{Family: "IPv4", Address: "192.168.1.100"},
					},
				},
			},
			expectError: false,
		},
		{
			name: "invalid interface type",
			interfaces: []upcloud.NetworkInterface{
				{Type: upcloud.InterfaceType("invalid")},
			},
			expectError:    true,
			errorSubstring: "has invalid type: invalid",
		},
		{
			name: "private interface without UUID",
			interfaces: []upcloud.NetworkInterface{
				{Type: upcloud.InterfaceTypePrivate},
			},
			expectError:    true,
			errorSubstring: "private network requires network UUID",
		},
		{
			name: "private interface with invalid UUID",
			interfaces: []upcloud.NetworkInterface{
				{
					Type:    upcloud.InterfaceTypePrivate,
					Network: "not-a-uuid",
				},
			},
			expectError:    true,
			errorSubstring: "invalid network UUID",
		},
		{
			name: "invalid IP family",
			interfaces: []upcloud.NetworkInterface{
				{
					Type: upcloud.InterfaceTypePublic,
					IPAddresses: []upcloud.IPAddress{
						{Family: "IPv5"},
					},
				},
			},
			expectError:    true,
			errorSubstring: "invalid IP family 'IPv5'",
		},
		{
			name: "invalid IP address",
			interfaces: []upcloud.NetworkInterface{
				{
					Type: upcloud.InterfaceTypePublic,
					IPAddresses: []upcloud.IPAddress{
						{Family: "IPv4", Address: "invalid-ip"},
					},
				},
			},
			expectError:    true,
			errorSubstring: "invalid IP address 'invalid-ip'",
		},
		{
			name: "IP family mismatch - IPv4 family with IPv6 address",
			interfaces: []upcloud.NetworkInterface{
				{
					Type: upcloud.InterfaceTypePublic,
					IPAddresses: []upcloud.IPAddress{
						{Family: "IPv4", Address: "2001:db8::1"},
					},
				},
			},
			expectError:    true,
			errorSubstring: "IP family is IPv4 but address is IPv6",
		},
		{
			name: "IP family mismatch - IPv6 family with IPv4 address",
			interfaces: []upcloud.NetworkInterface{
				{
					Type: upcloud.InterfaceTypePublic,
					IPAddresses: []upcloud.IPAddress{
						{Family: "IPv6", Address: "192.168.1.1"},
					},
				},
			},
			expectError:    true,
			errorSubstring: "IP family is IPv6 but address is IPv4",
		},
		{
			name: "multiple interfaces with mixed errors",
			interfaces: []upcloud.NetworkInterface{
				{
					Type: upcloud.InterfaceTypePublic,
					IPAddresses: []upcloud.IPAddress{
						{Family: "IPv4", Default: true},
					},
				},
				{
					Type: upcloud.InterfaceType("invalid"),
				},
				{
					Type:    upcloud.InterfaceTypePrivate,
					Network: "bad-uuid",
				},
			},
			expectError:    true,
			errorSubstring: "has invalid type",
		},
		{
			name:        "empty interfaces slice",
			interfaces:  []upcloud.NetworkInterface{},
			expectError: false,
		},
		{
			name: "interface with empty IP addresses",
			interfaces: []upcloud.NetworkInterface{
				{
					Type:        upcloud.InterfaceTypeUtility,
					IPAddresses: []upcloud.IPAddress{},
				},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := &upcloud.Config{
				Username:          "testuser",
				Password:          "testpass",
				Zone:              "fi-hel1",
				StorageUUID:       "01000000-0000-4000-8000-000030060200",
				NetworkInterfaces: tt.interfaces,
			}

			_, err := c.Prepare(map[string]interface{}{})

			if tt.expectError {
				assert.Error(t, err, "expected validation errors")
				if tt.errorSubstring != "" {
					assert.Contains(t, err.Error(), tt.errorSubstring)
				}
			} else {
				assert.NoError(t, err, "unexpected validation errors")
			}
		})
	}
}

func TestConfig_Prepare_LegacyStorageFieldsBecomeTheFirstStorage(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
			"storage_size": 50,
			"storage_tier": "standard",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)

	// the deprecated single-storage options describe the disk the server boots from
	require.Len(t, c.Storage, 1)
	assert.Equal(t, "01000000-0000-4000-8000-000030060200", c.Storage[0].UUID)
	assert.Equal(t, 50, c.Storage[0].Size)
	assert.Equal(t, "standard", c.Storage[0].Tier)
}

func TestConfig_Prepare_LegacyStorageNameBecomesTheFirstStorage(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_name": "ubuntu server 24.04",
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)

	// no UUID yet: it is resolved from the name at build time
	require.Len(t, c.Storage, 1)
	assert.Empty(t, c.Storage[0].UUID)
	assert.Equal(t, 25, c.Storage[0].Size)
	assert.Equal(t, "maxiops", c.Storage[0].Tier)
}

func TestConfig_Prepare_StorageBlocksCannotBeCombinedWithLegacyFields(t *testing.T) {
	t.Parallel()
	for _, option := range []struct {
		name  string
		value interface{}
	}{
		{"storage_uuid", "01000000-0000-4000-8000-000030060200"},
		{"storage_name", "ubuntu server 24.04"},
		{"storage_size", 50},
		{"storage_tier", "standard"},
		{"template_name", "my-template"},
		{"template_prefix", "my-prefix"},
		{"template_labels", map[string]string{"a": "b"}},
	} {
		t.Run(option.name, func(t *testing.T) {
			t.Parallel()
			c := &upcloud.Config{}
			raws := []interface{}{
				map[string]interface{}{
					"username":  "testuser",
					"password":  "testpass",
					"zone":      "fi-hel1",
					option.name: option.value,
					"storage": []map[string]interface{}{
						{"uuid": "01000000-0000-4000-8000-000030060201"},
					},
				},
			}

			_, err := c.Prepare(raws...)
			require.Error(t, err)
			assert.Contains(t, err.Error(), option.name)
		})
	}
}

func TestConfig_Prepare_StorageBlocks(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
			"zone":     "fi-hel1",
			"storage": []map[string]interface{}{
				{"uuid": "01000000-0000-4000-8000-000030060201", "size": 50},
				{"uuid": "01000000-0000-4000-8000-000030060202", "tier": "archive"},
			},
		},
	}

	warns, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Empty(t, warns)

	require.Len(t, c.Storage, 2)
	assert.Equal(t, "01000000-0000-4000-8000-000030060201", c.Storage[0].UUID)
	assert.Equal(t, 50, c.Storage[0].Size)
	assert.Equal(t, "maxiops", c.Storage[0].Tier)
	assert.Equal(t, "01000000-0000-4000-8000-000030060202", c.Storage[1].UUID)
	assert.Zero(t, c.Storage[1].Size)
	assert.Equal(t, "archive", c.Storage[1].Tier)
}

func TestConfig_Prepare_Storage_DefaultTier(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
			"zone":     "fi-hel1",
			"storage": []map[string]interface{}{
				{"uuid": "01000000-0000-4000-8000-000030060201"},
			},
		},
	}

	_, err := c.Prepare(raws...)
	assert.NoError(t, err)

	require.Len(t, c.Storage, 1)
	assert.Equal(t, "maxiops", c.Storage[0].Tier)
}

func TestConfig_validateStorage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		storage        []upcloud.Storage
		expectError    bool
		errorSubstring string
	}{
		{
			name:           "no storage at all",
			storage:        nil,
			expectError:    true,
			errorSubstring: "at least one 'storage' block must be specified",
		},
		{
			name:           "empty storage slice",
			storage:        []upcloud.Storage{},
			expectError:    true,
			errorSubstring: "at least one 'storage' block must be specified",
		},
		{
			name: "valid storage",
			storage: []upcloud.Storage{
				{UUID: "01000000-0000-4000-8000-000030060201", Size: 50, Tier: "maxiops"},
			},
			expectError: false,
		},
		{
			name: "several valid storages",
			storage: []upcloud.Storage{
				{UUID: "01000000-0000-4000-8000-000030060201"},
				{UUID: "01000000-0000-4000-8000-000030060202", Size: 50},
			},
			expectError: false,
		},
		{
			name: "empty boot storage",
			storage: []upcloud.Storage{
				{Size: 50},
			},
		},
		{
			name: "empty additional storage",
			storage: []upcloud.Storage{
				{UUID: "01000000-0000-4000-8000-000030060201"},
				{Size: 10},
			},
		},
		{
			name: "empty storage without size",
			storage: []upcloud.Storage{
				{UUID: "01000000-0000-4000-8000-000030060201"},
				{},
			},
			expectError:    true,
			errorSubstring: "storage 1: 'size' must be specified for an empty storage",
		},
		{
			name: "invalid storage uuid",
			storage: []upcloud.Storage{
				{UUID: "not-a-uuid"},
			},
			expectError:    true,
			errorSubstring: "storage 0: invalid storage UUID 'not-a-uuid'",
		},
		{
			name: "negative size",
			storage: []upcloud.Storage{
				{UUID: "01000000-0000-4000-8000-000030060201", Size: -1},
			},
			expectError:    true,
			errorSubstring: "storage 0: 'size' must not be negative",
		},
		{
			name: "negative empty storage size",
			storage: []upcloud.Storage{
				{Size: -1},
			},
			expectError:    true,
			errorSubstring: "storage 0: 'size' must not be negative",
		},
		{
			name: "error reports the offending index",
			storage: []upcloud.Storage{
				{UUID: "01000000-0000-4000-8000-000030060201"},
				{UUID: "not-a-uuid"},
			},
			expectError:    true,
			errorSubstring: "storage 1: invalid storage UUID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := &upcloud.Config{
				Username: "testuser",
				Password: "testpass",
				Zone:     "fi-hel1",
				Storage:  tt.storage,
			}

			_, err := c.Prepare(map[string]interface{}{})

			if tt.expectError {
				assert.Error(t, err, "expected validation errors")
				if tt.errorSubstring != "" {
					assert.Contains(t, err.Error(), tt.errorSubstring)
				}
			} else {
				assert.NoError(t, err, "unexpected validation errors")
			}
		})
	}
}

func TestConfig_Prepare_StorageArtifact(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		artifact       interface{}
		expected       string
		errorSubstring string
	}{
		{
			name:     "defaults to template",
			artifact: nil,
			expected: "template",
		},
		{
			name:     "explicit template",
			artifact: "template",
			expected: "template",
		},
		{
			name:     "storage",
			artifact: "storage",
			expected: "storage",
		},
		{
			name:           "none only",
			artifact:       "none",
			errorSubstring: `at least one 'storage' block must have 'artifact' other than "none"`,
		},
		{
			name:           "unknown artifact",
			artifact:       "snapshot",
			errorSubstring: `storage 0: 'artifact' must be one of "template", "storage" or "none", got "snapshot"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			block := map[string]interface{}{"uuid": "01000000-0000-4000-8000-000030060200"}
			if tt.artifact != nil {
				block["artifact"] = tt.artifact
			}

			c := &upcloud.Config{}
			_, err := c.Prepare(map[string]interface{}{
				"username": "testuser",
				"password": "testpass",
				"zone":     "fi-hel1",
				"storage":  []map[string]interface{}{block},
			})

			if tt.errorSubstring != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorSubstring)
				return
			}
			require.NoError(t, err)
			require.Len(t, c.Storage, 1)
			assert.Equal(t, tt.expected, c.Storage[0].Artifact)
		})
	}
}

func TestConfig_Prepare_StorageArtifactNoneWithOtherArtifact(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	_, err := c.Prepare(map[string]interface{}{
		"username": "testuser",
		"password": "testpass",
		"zone":     "fi-hel1",
		"storage": []map[string]interface{}{
			{"uuid": "01000000-0000-4000-8000-000030060200"},
			{"size": 10, "artifact": "none"},
		},
	})

	require.NoError(t, err)
	require.Len(t, c.Storage, 2)
	assert.Equal(t, "template", c.Storage[0].Artifact)
	assert.Equal(t, "none", c.Storage[1].Artifact)
}

func TestConfig_Prepare_LegacyStorageProducesTemplate(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	_, err := c.Prepare(map[string]interface{}{
		"username":     "testuser",
		"password":     "testpass",
		"zone":         "fi-hel1",
		"storage_uuid": "01000000-0000-4000-8000-000030060200",
	})

	require.NoError(t, err)
	require.Len(t, c.Storage, 1)
	assert.Equal(t, "template", c.Storage[0].Artifact)
}

func TestConfig_Prepare_CloneZonesRequireTemplateArtifact(t *testing.T) {
	t.Parallel()
	prepare := func(t *testing.T, artifacts ...string) error {
		t.Helper()
		blocks := make([]map[string]interface{}, 0, len(artifacts))
		for _, artifact := range artifacts {
			blocks = append(blocks, map[string]interface{}{"size": 10, "artifact": artifact})
		}

		c := &upcloud.Config{}
		_, err := c.Prepare(map[string]interface{}{
			"username":    "testuser",
			"password":    "testpass",
			"zone":        "fi-hel1",
			"clone_zones": []string{"nl-ams1"},
			"storage":     blocks,
		})
		if err != nil {
			return fmt.Errorf("prepare config: %w", err)
		}
		return nil
	}

	// a regular storage can be cloned into any zone, so a per-zone set of them makes no sense
	err := prepare(t, "storage")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `'clone_zones' requires at least one storage with "template" artifact`)

	// the zones apply to the disks that produce templates
	assert.NoError(t, prepare(t, "template", "storage"))
}

func TestConfig_Prepare_TemplateArtifactAllowsCloneZones(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	raws := []interface{}{
		map[string]any{
			"username":     "testuser",
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
			"clone_zones":  []string{"nl-ams1"},
		},
	}

	_, err := c.Prepare(raws...)
	assert.NoError(t, err)
	assert.Equal(t, []string{"nl-ams1"}, c.CloneZones)
}

func TestConfig_Prepare_StorageTitles(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	_, err := c.Prepare(map[string]interface{}{
		"username": "testuser",
		"password": "testpass",
		"zone":     "fi-hel1",
		"storage": []map[string]interface{}{
			{"size": 10},
			{"size": 10},
			{"size": 10, "title": "my-data"},
			{"size": 10, "title_prefix": "my-prefix"},
		},
	})

	require.NoError(t, err)
	require.Len(t, c.Storage, 4)
	assert.Equal(t, "packer-build-disk1", c.Storage[0].TitlePrefix)
	assert.Equal(t, "packer-build-disk2", c.Storage[1].TitlePrefix)
	assert.Equal(t, "my-data", c.Storage[2].Title)
	assert.Empty(t, c.Storage[2].TitlePrefix)
	assert.Equal(t, "my-prefix", c.Storage[3].TitlePrefix)
	assert.Empty(t, c.TemplatePrefix)

	// the suffix is only omitted when a single storage is defined
	c = &upcloud.Config{}
	_, err = c.Prepare(map[string]interface{}{
		"username": "testuser",
		"password": "testpass",
		"zone":     "fi-hel1",
		"storage":  []map[string]interface{}{{"size": 10}},
	})
	require.NoError(t, err)
	require.Len(t, c.Storage, 1)
	assert.Equal(t, "packer-build", c.Storage[0].TitlePrefix)
}

func TestConfig_Prepare_StorageTitleValidation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		block          map[string]interface{}
		errorSubstring string
	}{
		{
			name:           "title and title_prefix",
			block:          map[string]interface{}{"title": "a", "title_prefix": "b"},
			errorSubstring: "storage 1: you can either use 'title_prefix' or 'title'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			block := map[string]interface{}{"size": 10}
			for k, v := range tt.block {
				block[k] = v
			}

			c := &upcloud.Config{}
			_, err := c.Prepare(map[string]interface{}{
				"username": "testuser",
				"password": "testpass",
				"zone":     "fi-hel1",
				"storage":  []map[string]interface{}{{"size": 10}, block},
			})

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errorSubstring)
		})
	}
}

func TestConfig_Prepare_LegacyTemplateTitleBecomesTheFirstStorageTitle(t *testing.T) {
	t.Parallel()
	prepare := func(option, value string) *upcloud.Config {
		c := &upcloud.Config{}
		_, err := c.Prepare(map[string]interface{}{
			"username":     "testuser",
			"password":     "testpass",
			"zone":         "fi-hel1",
			"storage_uuid": "01000000-0000-4000-8000-000030060200",
			option:         value,
		})
		require.NoError(t, err)
		require.Len(t, c.Storage, 1)
		return c
	}

	c := prepare("template_name", "my-template")
	assert.Equal(t, "my-template", c.Storage[0].Title)
	assert.Empty(t, c.Storage[0].TitlePrefix)

	c = prepare("template_prefix", "my-prefix")
	assert.Empty(t, c.Storage[0].Title)
	assert.Equal(t, "my-prefix", c.Storage[0].TitlePrefix)

	c = &upcloud.Config{}
	_, err := c.Prepare(map[string]interface{}{
		"username":     "testuser",
		"password":     "testpass",
		"zone":         "fi-hel1",
		"storage_uuid": "01000000-0000-4000-8000-000030060200",
	})
	require.NoError(t, err)
	assert.Equal(t, "custom-image", c.Storage[0].TitlePrefix)
}

func TestConfig_Prepare_StorageLabels(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	_, err := c.Prepare(map[string]interface{}{
		"username": "testuser",
		"password": "testpass",
		"zone":     "fi-hel1",
		"storage": []map[string]interface{}{
			{"size": 10, "labels": map[string]string{"environment": "test"}},
			{"size": 10},
		},
	})

	require.NoError(t, err)
	require.Len(t, c.Storage, 2)
	assert.Equal(t, map[string]string{"environment": "test"}, c.Storage[0].Labels)
	assert.Empty(t, c.Storage[1].Labels)
}

func TestConfig_Prepare_LegacyTemplateLabelsBecomeTheFirstStorageLabels(t *testing.T) {
	t.Parallel()
	c := &upcloud.Config{}
	_, err := c.Prepare(map[string]interface{}{
		"username":        "testuser",
		"password":        "testpass",
		"zone":            "fi-hel1",
		"storage_uuid":    "01000000-0000-4000-8000-000030060200",
		"template_labels": map[string]string{"environment": "test"},
	})

	require.NoError(t, err)
	require.Len(t, c.Storage, 1)
	assert.Equal(t, map[string]string{"environment": "test"}, c.Storage[0].Labels)
}
