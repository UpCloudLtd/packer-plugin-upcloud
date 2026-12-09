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
	titles    map[string]string
	labels    map[string]map[string]string // UUID of the labeled storage -> labels
}

type cloneCall struct {
	title  string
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

func (f *createTemplateDriver) CloneStorage(_ context.Context, storageUUID, zone, title, _ string) (*upcloudapi.Storage, error) {
	uuid := fmt.Sprintf("clone-%d", len(f.clones))
	f.clones = append(f.clones, cloneCall{source: storageUUID, zone: zone, title: title, result: uuid})
	return &upcloudapi.Storage{UUID: uuid, Type: upcloudapi.StorageTypeNormal, Zone: zone}, nil
}

func (f *createTemplateDriver) CreateTemplate(_ context.Context, storageUUID, title string, labels map[string]string) (*upcloudapi.Storage, error) {
	f.templates = append(f.templates, storageUUID)
	f.setLabels("template-of-"+storageUUID, labels)
	if f.titles == nil {
		f.titles = map[string]string{}
	}
	f.titles[storageUUID] = title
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
		Zone:       "fi-hel1",
		CloneZones: []string{"nl-ams1"},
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

func TestStepCreateTemplate_Titles(t *testing.T) {
	t.Parallel()

	d := &createTemplateDriver{disks: []string{"disk-1", "disk-2", "disk-3", "disk-4"}}
	state := new(multistep.BasicStateBag)
	state.Put("server_uuid", "server-uuid")
	state.Put("ui", &packer.MockUi{})
	state.Put("driver", driver.Driver(d))

	step := &upcloud.StepCreateTemplate{Config: &upcloud.Config{
		Zone: "fi-hel1",
		Storage: []upcloud.Storage{
			{Title: "my-boot-disk", Artifact: upcloud.ArtifactTemplate},
			{TitlePrefix: "my-prefix", Artifact: upcloud.ArtifactTemplate},
			{TitlePrefix: "my-data", Artifact: upcloud.ArtifactStorage},
			{Artifact: upcloud.ArtifactTemplate},
		},
	}}

	require.Equal(t, multistep.ActionContinue, step.Run(context.Background(), state))

	// a title is used as is, a prefix is followed by a timestamp and the default prefix by the
	// position of the storage
	assert.Equal(t, "my-boot-disk", d.titles["disk-1"])
	assert.Regexp(t, `^my-prefix-\d{8}-\d{6}$`, d.titles["disk-2"])
	assert.Regexp(t, `^packer-build-disk4-\d{8}-\d{6}$`, d.titles["disk-4"])
	require.Len(t, d.clones, 1)
	assert.Regexp(t, `^my-data-\d{8}-\d{6}$`, d.clones[0].title)

	// the prefixes are recorded for the metadata of the artifacts
	prefixes, ok := state.Get("artifact_title_prefixes").(map[string]string)
	require.True(t, ok)
	assert.Equal(t, map[string]string{
		"template-of-disk-1": "",
		"template-of-disk-2": "my-prefix",
		"template-of-disk-4": "packer-build-disk4",
		"clone-0":            "my-data",
	}, prefixes)
}

func (f *createTemplateDriver) setLabels(uuid string, labels map[string]string) {
	if len(labels) == 0 {
		return
	}
	if f.labels == nil {
		f.labels = map[string]map[string]string{}
	}
	f.labels[uuid] = labels
}

func (f *createTemplateDriver) SetStorageLabels(_ context.Context, storageUUID string, labels map[string]string) (*upcloudapi.Storage, error) {
	f.setLabels(storageUUID, labels)
	return &upcloudapi.Storage{UUID: storageUUID, Type: upcloudapi.StorageTypeNormal}, nil
}

func TestStepCreateTemplate_Labels(t *testing.T) {
	t.Parallel()

	d := &createTemplateDriver{disks: []string{"disk-1", "disk-2", "disk-3"}}
	state := new(multistep.BasicStateBag)
	state.Put("server_uuid", "server-uuid")
	state.Put("ui", &packer.MockUi{})
	state.Put("driver", driver.Driver(d))

	step := &upcloud.StepCreateTemplate{Config: &upcloud.Config{
		Zone:       "fi-hel1",
		CloneZones: []string{"nl-ams1"},
		Storage: []upcloud.Storage{
			{Artifact: upcloud.ArtifactTemplate, Labels: map[string]string{"disk": "boot"}},
			{Artifact: upcloud.ArtifactStorage, Labels: map[string]string{"disk": "data"}},
			{Artifact: upcloud.ArtifactStorage},
		},
	}}

	require.Equal(t, multistep.ActionContinue, step.Run(context.Background(), state))

	// the labels of a storage are applied to its template in every zone and to its regular storage
	assert.Equal(t, map[string]map[string]string{
		"template-of-disk-1":  {"disk": "boot"},
		"template-of-clone-0": {"disk": "boot"},
		"clone-1":             {"disk": "data"},
	}, d.labels)
}

func TestStepCreateTemplate_ArtifactSources(t *testing.T) {
	t.Parallel()

	d := &createTemplateDriver{disks: []string{"disk-1", "disk-2", "disk-3"}}
	state := new(multistep.BasicStateBag)
	state.Put("server_uuid", "server-uuid")
	state.Put("ui", &packer.MockUi{})
	state.Put("driver", driver.Driver(d))
	// the boot disk and the last disk have a source, the one in the middle was created empty
	state.Put("source_storages", []*upcloudapi.Storage{{UUID: "boot-source"}, nil, {UUID: "data-source"}})

	step := &upcloud.StepCreateTemplate{Config: &upcloud.Config{
		Zone:       "fi-hel1",
		CloneZones: []string{"nl-ams1"},
		Storage: []upcloud.Storage{
			{Artifact: upcloud.ArtifactTemplate},
			{Artifact: upcloud.ArtifactTemplate},
			{Artifact: upcloud.ArtifactStorage},
		},
	}}

	require.Equal(t, multistep.ActionContinue, step.Run(context.Background(), state))

	sources, ok := state.Get("artifact_sources").(map[string]*upcloudapi.Storage)
	require.True(t, ok)

	// the templates of the zone clones come from the same source as the template of the disk
	got := map[string]string{}
	for uuid, source := range sources {
		got[uuid] = source.UUID
	}
	assert.Equal(t, map[string]string{
		"template-of-disk-1":  "boot-source",
		"template-of-clone-0": "boot-source",
		"clone-2":             "data-source",
	}, got)
}
