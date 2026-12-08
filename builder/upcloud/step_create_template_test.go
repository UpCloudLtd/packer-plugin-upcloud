//go:build !integration

package upcloud_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/UpCloudLtd/packer-plugin-upcloud/builder/upcloud"
	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
	upcloudapi "github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"
)

// createTemplateDriver fakes the server disks and records what is made out of them.
type createTemplateDriver struct {
	driver.Driver
	disks     []string
	clones    []cloneCall
	templates []string // UUIDs of the templatized storages
}

type cloneCall struct {
	source string
	zone   string
	result string
}

func (f *createTemplateDriver) GetServerStorages(_ context.Context, _ string) ([]upcloudapi.ServerStorageDevice, error) {
	devices := make([]upcloudapi.ServerStorageDevice, 0, len(f.disks))
	for _, uuid := range f.disks {
		devices = append(devices, upcloudapi.ServerStorageDevice{UUID: uuid, Tier: "maxiops"})
	}
	return devices, nil
}

func (f *createTemplateDriver) CloneStorage(_ context.Context, storageUUID, zone, _, _ string) (*upcloudapi.Storage, error) {
	uuid := fmt.Sprintf("clone-%d", len(f.clones))
	f.clones = append(f.clones, cloneCall{source: storageUUID, zone: zone, result: uuid})
	return &upcloudapi.Storage{UUID: uuid, Type: upcloudapi.StorageTypeNormal, Zone: zone}, nil
}

func (f *createTemplateDriver) CreateTemplate(_ context.Context, storageUUID, title string, _ map[string]string) (*upcloudapi.Storage, error) {
	f.templates = append(f.templates, storageUUID)
	return &upcloudapi.Storage{UUID: "template-of-" + storageUUID, Title: title, Type: upcloudapi.StorageTypeTemplate}, nil
}

func TestStepCreateTemplate_ArtifactPerStorage(t *testing.T) {
	t.Parallel()

	d := &createTemplateDriver{disks: []string{"disk-1", "disk-2", "disk-3", "disk-4"}}
	state := new(multistep.BasicStateBag)
	state.Put("server_uuid", "server-uuid")
	state.Put("ui", &packer.MockUi{})
	state.Put("driver", driver.Driver(d))

	step := &upcloud.StepCreateTemplate{Config: &upcloud.Config{
		Zone:           "fi-hel1",
		CloneZones:     []string{"nl-ams1"},
		TemplatePrefix: "test",
		Storage: []upcloud.Storage{
			{Artifact: upcloud.ArtifactTemplate},
			{Artifact: upcloud.ArtifactStorage},
			{Artifact: upcloud.ArtifactTemplate},
			{Artifact: upcloud.ArtifactNone},
		},
	}}

	require.Equal(t, multistep.ActionContinue, step.Run(context.Background(), state))

	// every template disk is templatized in the build zone and cloned and templatized in each of
	// the clone zones, whereas the regular storage is not templatized
	assert.Len(t, d.templates, 4)
	assert.Contains(t, d.templates, "disk-1")
	assert.Contains(t, d.templates, "disk-3")
	assert.NotContains(t, d.templates, "disk-2")
	assert.NotContains(t, d.templates, "disk-4")

	// the regular storage is cloned once, to the build zone
	zonesBySource := map[string][]string{}
	for _, clone := range d.clones {
		zonesBySource[clone.source] = append(zonesBySource[clone.source], clone.zone)
	}
	assert.Equal(t, []string{"fi-hel1"}, zonesBySource["disk-2"])
	assert.Equal(t, []string{"nl-ams1"}, zonesBySource["disk-1"])
	assert.Equal(t, []string{"nl-ams1"}, zonesBySource["disk-3"])

	// nothing is created out of the disk with no artifact
	assert.NotContains(t, zonesBySource, "disk-4")

	artifacts, ok := state.Get("templates").([]*upcloudapi.Storage)
	require.True(t, ok)
	require.Len(t, artifacts, 5)

	var templates, storages int
	for _, artifact := range artifacts {
		switch artifact.Type {
		case upcloudapi.StorageTypeTemplate:
			templates++
		case upcloudapi.StorageTypeNormal:
			storages++
		}
	}
	assert.Equal(t, 4, templates)
	assert.Equal(t, 1, storages)

	// only the zone clones of the template disks are intermediate and left for cleanup
	cleanup, ok := state.Get("cleanup_storage_uuids").([]string)
	require.True(t, ok)
	var wantCleanup []string
	for _, clone := range d.clones {
		if clone.source != "disk-2" {
			wantCleanup = append(wantCleanup, clone.result)
		}
	}
	assert.ElementsMatch(t, wantCleanup, cleanup)
}
