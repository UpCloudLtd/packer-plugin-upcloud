//go:build !integration

package driver //nolint:testpackage // tests the unexported request construction

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud/request"
)

func TestPrepareCreateRequest_StorageActions(t *testing.T) {
	t.Parallel()

	d := &driver{config: &DriverConfig{}}
	result := d.prepareCreateRequest(&ServerOpts{
		Storage: []StorageDevice{
			{UUID: "source-uuid", Size: 25, Tier: "maxiops"},
			{Size: 10, Tier: "standard"},
		},
	})

	require.Len(t, result.StorageDevices, 2)
	assert.Equal(t, request.CreateServerStorageDeviceActionClone, result.StorageDevices[0].Action)
	assert.Equal(t, "source-uuid", result.StorageDevices[0].Storage)
	assert.Equal(t, 25, result.StorageDevices[0].Size)
	assert.Equal(t, request.CreateServerStorageDeviceActionCreate, result.StorageDevices[1].Action)
	assert.Empty(t, result.StorageDevices[1].Storage)
	assert.Equal(t, 10, result.StorageDevices[1].Size)
	assert.Equal(t, "standard", result.StorageDevices[1].Tier)
}
