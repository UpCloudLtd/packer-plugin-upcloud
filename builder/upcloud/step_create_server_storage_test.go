//go:build !integration

package upcloud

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

type serverTestDriver struct {
	driver.Driver
	storageCalls int
	serverOpts   *driver.ServerOpts
}

func (d *serverTestDriver) GetStorage(_ context.Context, uuid, name string) (*upcloud.Storage, error) {
	d.storageCalls++
	return &upcloud.Storage{UUID: uuid, Title: name}, nil
}

func (d *serverTestDriver) CreateServer(_ context.Context, opts *driver.ServerOpts) (*upcloud.ServerDetails, error) {
	d.serverOpts = opts
	return &upcloud.ServerDetails{}, nil
}

func TestCreateServerWithEmptyBootStorage(t *testing.T) {
	t.Parallel()

	state := &multistep.BasicStateBag{}
	step := &StepCreateServer{
		Config:        &Config{Storage: []Storage{{Size: 10, Tier: "standard"}}},
		GeneratedData: &packerbuilderdata.GeneratedData{State: state},
	}
	drv := &serverTestDriver{}
	ui := &packer.MockUi{}

	storage, err := step.getStorage(context.Background(), ui, drv)
	require.NoError(t, err)
	assert.Nil(t, storage)
	assert.Zero(t, drv.storageCalls)

	server, err := step.createServer(context.Background(), ui, drv, storage, "ssh-key")
	require.NoError(t, err)
	require.Len(t, drv.serverOpts.Storage, 1)
	assert.Empty(t, drv.serverOpts.Storage[0].UUID)
	assert.Equal(t, 10, drv.serverOpts.Storage[0].Size)

	step.populateState(state, storage, server, &IPAddress{})
	_, hasSource := state.GetOk("source_template_uuid")
	assert.False(t, hasSource)
}

func TestGetStorageByLegacyName(t *testing.T) {
	t.Parallel()

	step := &StepCreateServer{Config: &Config{
		Storage:     []Storage{{Size: 25}},
		StorageName: "legacy-template",
	}}
	drv := &serverTestDriver{}

	storage, err := step.getStorage(context.Background(), &packer.MockUi{}, drv)
	require.NoError(t, err)
	require.NotNil(t, storage)
	assert.Equal(t, "legacy-template", storage.Title)
	assert.Equal(t, 1, drv.storageCalls)
}
