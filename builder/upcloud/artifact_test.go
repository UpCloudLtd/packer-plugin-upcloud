//go:build !integration

package upcloud //nolint:testpackage // not all fields can be exported in Artifact

import (
	"fmt"
	"testing"

	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/packer/registry/image"
	"github.com/stretchr/testify/assert"

	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"
)

func TestArtifact_impl(t *testing.T) {
	t.Parallel()
	var _ packersdk.Artifact = new(Artifact)
}

func TestArtifact_Id(t *testing.T) {
	t.Parallel()
	uuid1 := "some-uuid-1"
	uuid2 := "some-uuid-2"
	expected := fmt.Sprintf("%s,%s", uuid1, uuid2)

	templates := make([]*upcloud.Storage, 0, 2)
	templates = append(templates, &upcloud.Storage{UUID: uuid1}, &upcloud.Storage{UUID: uuid2})

	a := &Artifact{Templates: templates}
	result := a.Id()

	if result != expected {
		t.Errorf("Expected: %q, got: %q", expected, result)
	}
}

func TestArtifact_String(t *testing.T) {
	t.Parallel()
	expected := `Storage template created, UUID: some-uuid`

	templates := make([]*upcloud.Storage, 0, 1)
	templates = append(templates, &upcloud.Storage{UUID: "some-uuid"})

	a := &Artifact{Templates: templates}
	result := a.String()

	if result != expected {
		t.Errorf("Expected: %q, got: %q", expected, result)
	}
}

func TestArtifact_Metadata(t *testing.T) {
	t.Parallel()
	templates := make([]*upcloud.Storage, 0, 2)
	templates = append(templates,
		&upcloud.Storage{
			UUID:  "some-uuid",
			Size:  10,
			Title: "some-title",
			Zone:  "fi-hel1",
		},
		&upcloud.Storage{
			UUID:  "some-other-uuid",
			Size:  10,
			Title: "some-title",
			Zone:  "fi-hel2",
		},
	)

	a := &Artifact{
		Templates: templates,
		config: &Config{
			Zone:           "fi-hel1",
			CloneZones:     []string{"fi-hel2"},
			TemplatePrefix: "prefix",
		},
		StateData: map[string]interface{}{
			"source_storages": map[string]*upcloud.Storage{
				"some-uuid":       {UUID: "source-uuid", Title: "source-title"},
				"some-other-uuid": {UUID: "source-uuid", Title: "source-title"},
			},
		},
	}
	result := a.State(image.ArtifactStateURI)
	got, ok := result.([]*image.Image)
	if !ok {
		t.Fatalf("Expected []*image.Image, got %T", result)
	}
	want := &image.Image{
		ImageID:        "some-uuid",
		ProviderName:   "upcloud",
		ProviderRegion: "fi-hel1",
		Labels: map[string]string{
			"source":      "source-title",
			"source_id":   "source-uuid",
			"name":        "some-title",
			"name_prefix": "prefix",
			"size":        "10",
		},
		SourceImageID: "source-uuid",
	}
	assert.Equal(t, want, got[0])
}

func TestArtifact_String_StorageArtifact(t *testing.T) {
	t.Parallel()
	expected := `Storage created, UUID: some-uuid`

	a := &Artifact{
		Templates: []*upcloud.Storage{{UUID: "some-uuid", Type: upcloud.StorageTypeNormal}},
	}
	result := a.String()

	if result != expected {
		t.Errorf("Expected: %q, got: %q", expected, result)
	}
}

func TestArtifact_String_MixedArtifacts(t *testing.T) {
	t.Parallel()
	expected := `Storage template created, UUID: template-1,template-2; Storage created, UUID: storage-1`

	a := &Artifact{
		Templates: []*upcloud.Storage{
			{UUID: "template-1", Type: upcloud.StorageTypeTemplate},
			{UUID: "template-2", Type: upcloud.StorageTypeTemplate},
			{UUID: "storage-1", Type: upcloud.StorageTypeNormal},
		},
	}

	assert.Equal(t, expected, a.String())
	assert.Equal(t, "template-1,template-2,storage-1", a.Id())
}

func TestArtifact_Metadata_TitlePrefixes(t *testing.T) {
	t.Parallel()
	a := &Artifact{
		Templates: []*upcloud.Storage{
			{UUID: "uuid-1", Title: "my-prefix-20260101-120000"},
			{UUID: "uuid-2", Title: "my-title"},
		},
		config: &Config{},
		StateData: map[string]interface{}{
			"title_prefixes": map[string]string{"uuid-1": "my-prefix", "uuid-2": ""},
		},
	}

	got, ok := a.State(image.ArtifactStateURI).([]*image.Image)
	if !ok {
		t.Fatalf("Expected []*image.Image, got %T", a.State(image.ArtifactStateURI))
	}
	assert.Equal(t, "my-prefix", got[0].Labels["name_prefix"])
	assert.Empty(t, got[1].Labels["name_prefix"])
}

func TestArtifact_Metadata_SourcePerArtifact(t *testing.T) {
	t.Parallel()
	a := &Artifact{
		Templates: []*upcloud.Storage{
			{UUID: "boot-uuid"},
			{UUID: "data-uuid"},
			{UUID: "empty-uuid"},
		},
		config: &Config{},
		StateData: map[string]interface{}{
			"source_storages": map[string]*upcloud.Storage{
				"boot-uuid": {UUID: "boot-source-uuid", Title: "boot-source"},
				"data-uuid": {UUID: "data-source-uuid", Title: "data-source"},
			},
		},
	}

	got, ok := a.State(image.ArtifactStateURI).([]*image.Image)
	if !ok {
		t.Fatalf("Expected []*image.Image, got %T", a.State(image.ArtifactStateURI))
	}
	assert.Equal(t, "boot-source-uuid", got[0].SourceImageID)
	assert.Equal(t, "boot-source", got[0].Labels["source"])
	assert.Equal(t, "data-source-uuid", got[1].SourceImageID)
	assert.Equal(t, "data-source-uuid", got[1].Labels["source_id"])

	// an artifact of a storage that was created empty has no source to claim
	assert.Empty(t, got[2].SourceImageID)
	assert.NotContains(t, got[2].Labels, "source_id")
	assert.NotContains(t, got[2].Labels, "source")
}
