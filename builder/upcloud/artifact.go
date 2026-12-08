package upcloud

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/packer/registry/image"

	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"
)

// packersdk.Artifact implementation.
type Artifact struct {
	config *Config
	driver driver.Driver

	// Templates holds what the build produced: storage templates and detached regular storages,
	// depending on the 'artifact' of each configured storage.
	Templates []*upcloud.Storage

	// StateData should store data such as GeneratedData
	// to be shared with post-processors
	StateData map[string]interface{}
}

func (*Artifact) BuilderId() string { //nolint:revive // method is required by packer-plugin-sdk
	return BuilderID
}

func (a *Artifact) Files() []string {
	return []string{}
}

func (a *Artifact) Id() string { //nolint:revive // method is required by packer-plugin-sdk
	return joinUUIDs(a.Templates)
}

// String describes the created storage templates and detached regular storages separately, since
// one build can produce both.
func (a *Artifact) String() string {
	var templates, storages []*upcloud.Storage
	for _, t := range a.Templates {
		if t.Type == upcloud.StorageTypeNormal {
			storages = append(storages, t)
		} else {
			templates = append(templates, t)
		}
	}

	var descriptions []string
	if len(templates) > 0 || len(storages) == 0 {
		descriptions = append(descriptions, "Storage template created, UUID: "+joinUUIDs(templates))
	}
	if len(storages) > 0 {
		descriptions = append(descriptions, "Storage created, UUID: "+joinUUIDs(storages))
	}
	return strings.Join(descriptions, "; ")
}

func joinUUIDs(storages []*upcloud.Storage) string {
	result := make([]string, 0, len(storages))
	for _, s := range storages {
		result = append(result, s.UUID)
	}
	return strings.Join(result, ",")
}

func (a *Artifact) State(name string) interface{} {
	if name == image.ArtifactStateURI {
		images, err := a.buildHCPPackerRegistryMetadata()
		if err != nil {
			log.Printf("[DEBUG] error encountered when creating a registry image %v", err)
			return nil
		}
		return images
	}
	return a.StateData[name]
}

func (a *Artifact) Destroy() error {
	ctx, cancel := contextWithDefaultTimeout()
	defer cancel()
	for _, t := range a.Templates {
		err := a.driver.DeleteTemplate(ctx, t.UUID)
		if err != nil {
			return fmt.Errorf("failed to delete template %s: %w", t.UUID, err)
		}
	}
	return nil
}

func (a *Artifact) buildHCPPackerRegistryMetadata() ([]*image.Image, error) {
	var sourceTemplateUUID, sourceTemplateTitle string
	if v, ok := a.StateData["source_template_uuid"]; ok {
		if uuid, ok := v.(string); ok {
			sourceTemplateUUID = uuid
		}
	}

	if v, ok := a.StateData["source_template_title"]; ok {
		if title, ok := v.(string); ok {
			sourceTemplateTitle = title
		}
	}

	titlePrefixes, _ := a.StateData["title_prefixes"].(map[string]string)

	images := make([]*image.Image, 0)
	for _, template := range a.Templates {
		img, err := image.FromArtifact(a,
			image.WithID(template.UUID),
			image.WithRegion(template.Zone),
			image.WithProvider("upcloud"),
		)
		if err != nil {
			return images, fmt.Errorf("failed to create registry image for template %s: %w", template.UUID, err)
		}

		img.SourceImageID = sourceTemplateUUID
		img.Labels["source_id"] = sourceTemplateUUID
		img.Labels["source"] = sourceTemplateTitle
		img.Labels["name"] = template.Title
		img.Labels["name_prefix"] = a.titlePrefix(titlePrefixes, template.UUID)
		img.Labels["size"] = strconv.Itoa(template.Size)
		images = append(images, img)
	}
	return images, nil
}

// titlePrefix returns the title prefix the artifact was created with. The deprecated
// 'template_prefix' is the fallback for builds that did not record the prefixes.
func (a *Artifact) titlePrefix(titlePrefixes map[string]string, uuid string) string {
	if prefix, ok := titlePrefixes[uuid]; ok {
		return prefix
	}
	return a.config.TemplatePrefix
}
