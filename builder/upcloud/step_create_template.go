package upcloud

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/packerbuilderdata"

	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"
)

// StepCreateTemplate represents the step that creates a storage template from the newly created server.
type StepCreateTemplate struct {
	Config        *Config
	GeneratedData *packerbuilderdata.GeneratedData
}

// templateSource is a storage to templatize, together with the title to give the template.
type templateSource struct {
	storageUUID string
	title       string
	titlePrefix string
	labels      map[string]string
}

// Run runs the actual step.
func (s *StepCreateTemplate) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	serverUUIDRaw := state.Get("server_uuid")
	serverUUID, ok := serverUUIDRaw.(string)
	if !ok {
		return stepHaltWithError(state, errors.New("server_uuid is not of expected type"))
	}

	ui, ok := state.Get("ui").(packer.Ui)
	if !ok {
		return stepHaltWithError(state, errors.New("UI is not of expected type"))
	}
	drv, ok := state.Get("driver").(driver.Driver)
	if !ok {
		return stepHaltWithError(state, errors.New("driver is not of expected type"))
	}

	// get storage details for every disk of the server
	storages, err := drv.GetServerStorages(ctx, serverUUID)
	if err != nil {
		return stepHaltWithError(state, err)
	}

	result, err := s.createArtifacts(ctx, ui, drv, storages)
	if err != nil {
		return stepHaltWithError(state, err)
	}

	state.Put("cleanup_storage_uuids", result.cleanupStorageUUIDs)
	state.Put("templates", result.artifacts)
	state.Put("artifact_title_prefixes", result.titlePrefixes)

	return multistep.ActionContinue
}

// createdArtifacts is what the step produced out of the disks of the builder server.
type createdArtifacts struct {
	artifacts []*upcloud.Storage
	// cleanupStorageUUIDs are the intermediate storages that are not part of the artifacts.
	cleanupStorageUUIDs []string
	// titlePrefixes are the title prefixes of the artifacts by their UUID. Artifacts that were
	// given a full title have no prefix.
	titlePrefixes map[string]string
}

// createArtifacts produces the artifact configured for every disk of the builder server: a
// template, or a detached regular storage, or nothing. The templates come first, followed by the
// storages.
//
// A regular storage can be cloned into any zone, so one set of them serves every zone and
// 'clone_zones' only applies to the templates: each template disk gets a per-zone clone of it.
// Those intermediate clones are only there to be templatized, so they are returned for cleanup.
// The regular storages are the artifacts themselves, so there is nothing to clean up for them.
func (s *StepCreateTemplate) createArtifacts(
	ctx context.Context, ui packer.Ui, drv driver.Driver, storages []upcloud.ServerStorageDevice,
) (*createdArtifacts, error) {
	var (
		cleanupStorageUUID []string
		sources            []templateSource
		regularStorages    []*upcloud.Storage
	)
	titlePrefixes := map[string]string{}

	// evaluated once per build, so that every artifact of the same build shares the same timestamp
	now := getNowString()

	for i, storage := range storages {
		title, titlePrefix := s.titleForDisk(i, now)
		labels := s.labelsForDisk(i)

		artifact := s.artifactForDisk(i)
		if artifact == ArtifactNone {
			continue
		}

		if artifact == ArtifactStorage {
			clonedStorage, err := s.createStorage(ctx, ui, drv, storage, i, title, labels)
			if err != nil {
				return nil, err
			}
			regularStorages = append(regularStorages, clonedStorage)
			titlePrefixes[clonedStorage.UUID] = titlePrefix
			continue
		}

		sources = append(sources, templateSource{storageUUID: storage.UUID, title: title, titlePrefix: titlePrefix, labels: labels})

		for _, zone := range s.Config.CloneZones {
			ui.Say(fmt.Sprintf("Cloning storage %q to zone %q...", storage.UUID, zone))
			clonedTitle := fmt.Sprintf("packer-%s-cloned-disk%d", getNowString(), i+1)
			clonedStorage, err := drv.CloneStorage(ctx, storage.UUID, zone, clonedTitle, storage.Tier)
			if err != nil {
				return nil, fmt.Errorf("failed to clone disk %d: %w", i+1, err)
			}
			sources = append(sources, templateSource{storageUUID: clonedStorage.UUID, title: title, titlePrefix: titlePrefix, labels: labels})
			cleanupStorageUUID = append(cleanupStorageUUID, clonedStorage.UUID)
		}
	}
	ui.Say("Cloning completed...")

	templates, err := s.createTemplates(ctx, ui, drv, sources, titlePrefixes)
	if err != nil {
		return nil, err
	}

	return &createdArtifacts{
		artifacts:           append(templates, regularStorages...),
		cleanupStorageUUIDs: cleanupStorageUUID,
		titlePrefixes:       titlePrefixes,
	}, nil
}

// createStorage clones the disk at the given index into a detached regular storage in the build
// zone, and labels it.
func (s *StepCreateTemplate) createStorage(
	ctx context.Context, ui packer.Ui, drv driver.Driver, disk upcloud.ServerStorageDevice, diskIndex int, title string, labels map[string]string,
) (*upcloud.Storage, error) {
	ui.Say(fmt.Sprintf("Cloning storage %q...", disk.UUID))
	clonedStorage, err := drv.CloneStorage(ctx, disk.UUID, s.Config.Zone, title, disk.Tier)
	if err != nil {
		return nil, fmt.Errorf("failed to clone disk %d: %w", diskIndex+1, err)
	}
	if len(labels) > 0 {
		clonedStorage, err = drv.SetStorageLabels(ctx, clonedStorage.UUID, labels)
		if err != nil {
			return nil, fmt.Errorf("failed to label storage of disk %d: %w", diskIndex+1, err)
		}
	}
	ui.Say(fmt.Sprintf("Storage %q created...", clonedStorage.UUID))
	return clonedStorage, nil
}

// createTemplates templatizes the sources, and records the prefixes of the created templates.
func (s *StepCreateTemplate) createTemplates(
	ctx context.Context, ui packer.Ui, drv driver.Driver, sources []templateSource, titlePrefixes map[string]string,
) ([]*upcloud.Storage, error) {
	templates := make([]*upcloud.Storage, 0, len(sources))

	for _, source := range sources {
		ui.Say(fmt.Sprintf("Creating template for storage %q...", source.storageUUID))
		t, err := drv.CreateTemplate(ctx, source.storageUUID, source.title, source.labels)
		if err != nil {
			return nil, fmt.Errorf("failed to create template %q: %w", source.title, err)
		}

		templates = append(templates, t)
		titlePrefixes[t.UUID] = source.titlePrefix
		ui.Say(fmt.Sprintf("Template for storage %q created...", source.storageUUID))
	}

	return templates, nil
}

// artifactForDisk returns the artifact to produce out of the disk at the given index. The disks
// of the builder server are in the order of the configured storages.
func (s *StepCreateTemplate) artifactForDisk(diskIndex int) string {
	if diskIndex < len(s.Config.Storage) && s.Config.Storage[diskIndex].Artifact != "" {
		return s.Config.Storage[diskIndex].Artifact
	}
	return DefaultArtifact
}

// labelsForDisk returns the labels to give the artifact of the disk at the given index.
func (s *StepCreateTemplate) labelsForDisk(diskIndex int) map[string]string {
	if diskIndex < len(s.Config.Storage) {
		return s.Config.Storage[diskIndex].Labels
	}
	return nil
}

// titleForDisk returns the title to give the artifact of the disk at the given index, and the
// prefix of the title, if it was generated from one. The disks of the builder server are in the
// order of the configured storages.
func (s *StepCreateTemplate) titleForDisk(diskIndex int, timestamp string) (string, string) {
	var storage Storage
	if diskIndex < len(s.Config.Storage) {
		storage = s.Config.Storage[diskIndex]
	}

	// we either use title or prefix.
	if storage.Title != "" {
		return storage.Title, ""
	}
	prefix := storage.TitlePrefix
	if prefix == "" {
		prefix = defaultTitlePrefix(diskIndex, len(s.Config.Storage))
	}
	return fmt.Sprintf("%s-%s", prefix, timestamp), prefix
}

// Cleanup cleans up after the step.
func (s *StepCreateTemplate) Cleanup(state multistep.StateBag) {
	rawStorageUuids, ok := state.GetOk("cleanup_storage_uuids")

	if !ok {
		return
	}
	ctx, cancel := contextWithDefaultTimeout()
	defer cancel()
	storageUuids, ok := rawStorageUuids.([]string)
	if !ok {
		return
	}

	uiRaw := state.Get("ui")
	ui, ok := uiRaw.(packer.Ui)
	if !ok {
		return
	}
	driverRaw := state.Get("driver")
	driver, ok := driverRaw.(driver.Driver)
	if !ok {
		return
	}

	for _, uuid := range storageUuids {
		ui.Say(fmt.Sprintf("Delete storage %q...", uuid))

		err := driver.DeleteTemplate(ctx, uuid)
		if err != nil {
			ui.Error(err.Error())
		}
	}
}
