//go:build !integration

package upcloud //nolint:testpackage // the tests inspect the state populated by the step

import (
	"context"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/packerbuilderdata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"
)

// createServerDriver records the storage lookups and the server creation request.
type createServerDriver struct {
	driver.Driver
	storageCalls int
	serverOpts   *driver.ServerOpts
}

func (d *createServerDriver) GetStorage(_ context.Context, uuid, name string) (*upcloud.Storage, error) {
	d.storageCalls++
	return &upcloud.Storage{UUID: uuid, Title: name}, nil
}

func (d *createServerDriver) CreateServer(_ context.Context, opts *driver.ServerOpts) (*upcloud.ServerDetails, error) {
	d.serverOpts = opts
	return &upcloud.ServerDetails{
		Server: upcloud.Server{UUID: "server-uuid"},
		IPAddresses: upcloud.IPAddressSlice{
			{Access: upcloud.IPAddressAccessPublic, Family: upcloud.IPAddressFamilyIPv4, Address: "192.0.2.1"},
		},
	}, nil
}

func runCreateServer(t *testing.T, config *Config) (*createServerDriver, multistep.StateBag) {
	t.Helper()

	d := &createServerDriver{}
	state := new(multistep.BasicStateBag)
	state.Put("ui", &packer.MockUi{})
	state.Put("driver", driver.Driver(d))
	state.Put("ssh_key_public", "ssh-key")

	step := &StepCreateServer{
		Config:        config,
		GeneratedData: &packerbuilderdata.GeneratedData{State: state},
	}
	require.Equal(t, multistep.ActionContinue, step.Run(context.Background(), state))
	return d, state
}

func TestStepCreateServer_EmptyBootStorageHasNoSource(t *testing.T) {
	t.Parallel()

	d, state := runCreateServer(t, &Config{
		Storage: []Storage{{Size: 10, Tier: "standard"}},
	})

	assert.Zero(t, d.storageCalls)
	require.Len(t, d.serverOpts.Storage, 1)
	assert.Empty(t, d.serverOpts.Storage[0].UUID)
	assert.Equal(t, 10, d.serverOpts.Storage[0].Size)
	assert.Equal(t, []*upcloud.Storage{nil}, sourcesInState(t, state))
}

func TestStepCreateServer_ClonedBootStorageIsLookedUp(t *testing.T) {
	t.Parallel()

	d, state := runCreateServer(t, &Config{
		Storage: []Storage{{UUID: "source-uuid"}, {Size: 10}},
	})

	assert.Equal(t, 1, d.storageCalls)
	require.Len(t, d.serverOpts.Storage, 2)
	assert.Equal(t, "source-uuid", d.serverOpts.Storage[0].UUID)
	assert.Empty(t, d.serverOpts.Storage[1].UUID)

	// the empty storage has no source
	sources := sourcesInState(t, state)
	require.Len(t, sources, 2)
	assert.Equal(t, "source-uuid", sources[0].UUID)
	assert.Nil(t, sources[1])
}

func TestStepCreateServer_EverySourceIsLookedUp(t *testing.T) {
	t.Parallel()

	d, state := runCreateServer(t, &Config{
		Storage: []Storage{{Size: 10}, {UUID: "data-source-uuid"}, {UUID: "other-source-uuid", Size: 20}},
	})

	assert.Equal(t, 2, d.storageCalls)
	require.Len(t, d.serverOpts.Storage, 3)
	assert.Empty(t, d.serverOpts.Storage[0].UUID)
	assert.Equal(t, "data-source-uuid", d.serverOpts.Storage[1].UUID)
	assert.Equal(t, "other-source-uuid", d.serverOpts.Storage[2].UUID)

	sources := sourcesInState(t, state)
	require.Len(t, sources, 3)
	assert.Nil(t, sources[0])
	assert.Equal(t, "data-source-uuid", sources[1].UUID)
	assert.Equal(t, "other-source-uuid", sources[2].UUID)
}

func TestStepCreateServer_StorageNameIsLookedUp(t *testing.T) {
	t.Parallel()

	d, state := runCreateServer(t, &Config{
		Storage:     []Storage{{Size: 25}},
		StorageName: "legacy-template",
	})

	assert.Equal(t, 1, d.storageCalls)
	sources := sourcesInState(t, state)
	require.Len(t, sources, 1)
	assert.Equal(t, "legacy-template", sources[0].Title)
}

func sourcesInState(t *testing.T, state multistep.StateBag) []*upcloud.Storage {
	t.Helper()

	sources, ok := state.Get("source_storages").([]*upcloud.Storage)
	require.True(t, ok)
	return sources
}
